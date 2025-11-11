package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-ldap/ldap/v3"
	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

// Auth 认证服务接口
type Auth interface {
	Login(ctx context.Context, req *model.LoginRequest) (*model.LoginResponse, error)
	Logout(ctx context.Context, userID int64) error
	RefreshToken(ctx context.Context, refreshToken string) (*model.LoginResponse, error)
	ValidateToken(ctx context.Context, token string) (*model.User, error)
}

// AuthSourceRegistry 认证源注册表
type AuthSourceRegistry struct {
	sources map[string]func(ctx context.Context, username, password string) (*model.User, error)
}

// NewAuthSourceRegistry 创建认证源注册表
func NewAuthSourceRegistry() *AuthSourceRegistry {
	return &AuthSourceRegistry{
		sources: make(map[string]func(ctx context.Context, username, password string) (*model.User, error)),
	}
}

// Register 注册认证源
func (r *AuthSourceRegistry) Register(name string, authFunc func(ctx context.Context, username, password string) (*model.User, error)) {
	r.sources[name] = authFunc
}

// Get 获取认证源
func (r *AuthSourceRegistry) Get(name string) (func(ctx context.Context, username, password string) (*model.User, error), bool) {
	source, exists := r.sources[name]
	return source, exists
}

// NewLocalAuthSource 创建本地认证源
func NewLocalAuthSource(users Users, rsa RSAService) func(ctx context.Context, username, password string) (*model.User, error) {
	return func(ctx context.Context, username, password string) (*model.User, error) {
		// 查找用户
		user, err := users.Find(ctx, &model.UserFindOptions{Username: username})
		if err != nil {
			return nil, fmt.Errorf("用户不存在: %v", err)
		}

		// 解密密码
		decryptedPassword, err := rsa.Decrypt(password)
		if err != nil {
			return nil, fmt.Errorf("密码解密失败: %v", err)
		}

		// 验证密码
		if !verifyPassword(user.Password, decryptedPassword) {
			return nil, fmt.Errorf("密码错误")
		}

		// 检查用户状态
		if !user.Status {
			return nil, fmt.Errorf("用户已被禁用")
		}

		return user, nil
	}
}

func verifyPassword(hashedPassword, plainPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	return err == nil
}

// NewLDAPAuthSource 创建LDAP认证源
func NewLDAPAuthSource(configs Configs, users Users, rsa RSAService) func(ctx context.Context, username, password string) (*model.User, error) {
	return func(ctx context.Context, username, password string) (*model.User, error) {
		// 解密密码
		decryptedPassword, err := rsa.Decrypt(password)
		if err != nil {
			return nil, fmt.Errorf("密码解密失败: %v", err)
		}

		// 加载配置
		config, err := loadLDAPConfig(ctx, configs)
		if err != nil {
			return nil, err
		}

		// 连接LDAP服务器
		conn, err := connectLDAP(config)
		if err != nil {
			return nil, err
		}
		defer conn.Close()

		// 查找用户DN
		userDN, err := findUserDN(conn, config, username)
		if err != nil {
			return nil, fmt.Errorf("查找用户DN失败: %v", err)
		}

		// 绑定用户验证密码（使用解密后的密码）
		if err := conn.Bind(userDN, decryptedPassword); err != nil {
			return nil, fmt.Errorf("LDAP认证失败: %v", err)
		}

		// 重新绑定管理员账户以获取用户信息
		if err := conn.Bind(config.BindDN, config.Password); err != nil {
			return nil, fmt.Errorf("重新绑定管理员失败: %v", err)
		}

		// 获取用户信息
		userInfo, err := getUserInfo(conn, config, username)
		if err != nil {
			return nil, fmt.Errorf("获取用户信息失败: %v", err)
		}

		// 检查本地是否已有该用户
		user, err := users.Find(ctx, &model.UserFindOptions{
			ExternalID: userInfo.ID,
			UserSource: "ldap",
		})
		if err == nil && user != nil {
			return user, nil
		}

		// 如果本地没有该用户，则同步到本地
		user, err = syncUser(ctx, users, userInfo)
		if err != nil {
			return nil, fmt.Errorf("用户同步失败: %v", err)
		}

		return user, nil
	}
}

func loadLDAPConfig(ctx context.Context, configs Configs) (*model.LDAPConfig, error) {
	configValue, err := configs.Get(ctx, AuthLDAPKey)
	if err != nil {
		return nil, fmt.Errorf("LDAP配置不存在")
	}

	var ldapConfig model.LDAPConfig
	if err := json.Unmarshal([]byte(configValue), &ldapConfig); err != nil {
		return nil, fmt.Errorf("解析LDAP配置失败: %v", err)
	}

	return &ldapConfig, nil
}

func connectLDAP(config *model.LDAPConfig) (*ldap.Conn, error) {
	server := fmt.Sprintf("ldap://%s:%d", config.Server, config.Port)
	conn, err := ldap.DialURL(server)
	if err != nil {
		return nil, fmt.Errorf("连接LDAP服务器失败: %v", err)
	}

	if config.BindDN != "" && config.Password != "" {
		if err := conn.Bind(config.BindDN, config.Password); err != nil {
			conn.Close()
			return nil, fmt.Errorf("LDAP管理员绑定失败: %v", err)
		}
	}

	return conn, nil
}

func findUserDN(conn *ldap.Conn, config *model.LDAPConfig, username string) (string, error) {
	filter := fmt.Sprintf("(%s=%s)", config.UserAttr, username)
	searchBaseDN := config.SearchBaseDN
	if searchBaseDN == "" {
		searchBaseDN = config.BaseDN
	}

	searchRequest := ldap.NewSearchRequest(
		searchBaseDN,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		0, 0, false,
		filter,
		[]string{"dn"},
		nil,
	)

	result, err := conn.Search(searchRequest)
	if err != nil {
		return "", fmt.Errorf("LDAP搜索失败: %v", err)
	}

	if len(result.Entries) == 0 {
		return "", fmt.Errorf("用户不存在")
	}

	if len(result.Entries) > 1 {
		return "", fmt.Errorf("找到多个用户")
	}

	return result.Entries[0].DN, nil
}

func getUserInfo(conn *ldap.Conn, config *model.LDAPConfig, username string) (*model.OAuthUserInfo, error) {
	filter := fmt.Sprintf("(%s=%s)", config.UserAttr, username)
	searchBaseDN := config.SearchBaseDN
	if searchBaseDN == "" {
		searchBaseDN = config.BaseDN
	}

	searchRequest := ldap.NewSearchRequest(
		searchBaseDN,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		0, 0, false,
		filter,
		[]string{"cn", "sn", config.UserAttr, "displayName", "mail", "ou", "objectClass"},
		nil,
	)

	result, err := conn.Search(searchRequest)
	if err != nil {
		return nil, fmt.Errorf("LDAP搜索失败: %v", err)
	}

	if len(result.Entries) == 0 {
		return nil, fmt.Errorf("用户不存在")
	}

	entry := result.Entries[0]
	userInfo := &model.OAuthUserInfo{
		ID:       entry.DN,
		Username: username,
		Provider: "ldap",
	}

	if email := entry.GetAttributeValue("mail"); email != "" {
		userInfo.Email = email
	}

	if displayName := entry.GetAttributeValue("displayName"); displayName != "" {
		userInfo.Name = displayName
	} else if cn := entry.GetAttributeValue("cn"); cn != "" {
		userInfo.Name = cn
	} else {
		userInfo.Name = username
	}

	return userInfo, nil
}

func syncUser(ctx context.Context, users Users, userInfo *model.OAuthUserInfo) (*model.User, error) {
	user := &model.User{
		Username:   userInfo.Username,
		Email:      userInfo.Email,
		Nickname:   userInfo.Name,
		Phone:      "13888888888",
		Status:     true,
		UserSource: "ldap",
		ExternalID: userInfo.ID,
	}

	if err := users.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("创建用户失败: %v", err)
	}

	return user, nil
}

// AuthImpl 认证服务实现
type AuthImpl struct {
	db           *store.DB
	users        Users
	configs      Configs
	rsa          RSAService
	rbac         RBAC
	tokenService TokenService
	registry     *AuthSourceRegistry
}

// NewAuthService 创建认证服务
func NewAuthService(db *store.DB, users Users, configs Configs, rsa RSAService, rbac RBAC, tokenService TokenService) Auth {
	auth := &AuthImpl{
		db:           db,
		users:        users,
		configs:      configs,
		rsa:          rsa,
		rbac:         rbac,
		tokenService: tokenService,
		registry:     NewAuthSourceRegistry(),
	}

	// 注册认证源
	auth.registerAuthSources()

	return auth
}

// registerAuthSources 注册认证源
func (a *AuthImpl) registerAuthSources() {
	// 注册本地认证源
	localSource := NewLocalAuthSource(a.users, a.rsa)
	a.registry.Register("local", localSource)

	// 注册LDAP认证源
	ldapSource := NewLDAPAuthSource(a.configs, a.users, a.rsa)
	a.registry.Register("ldap", ldapSource)

	// TODO: 预留OAuth认证源扩展
	// oauthSource := NewOAuthAuthSource(a.configs, a.users)
	// a.registry.Register("github", oauthSource)
}

// Login 用户登录
func (a *AuthImpl) Login(ctx context.Context, req *model.LoginRequest) (*model.LoginResponse, error) {
	// 确定认证源
	authSource, exists := a.registry.Get(req.AuthType)
	if !exists {
		return nil, fmt.Errorf("认证源不存在: %s", req.AuthType)
	}

	// 执行认证
	user, err := authSource(ctx, req.Username, req.Password)
	if err != nil {
		return nil, fmt.Errorf("认证失败: %v", err)
	}

	// 更新最后登录时间
	user.LastLoginAt = time.Now().Unix()
	if err := a.users.Update(ctx, user, "last_login_at"); err != nil {
		log.Warn().Err(err).Int64("user_id", user.ID).Str("username", user.Username).Msg("更新最后登录时间失败")
	}

	// 颁发本地JWT Token
	accessToken, refreshToken, expiresIn, err := a.tokenService.GenerateToken(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("生成令牌失败: %v", err)
	}

	return &model.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		TokenType:    "Bearer",
		User:         user,
	}, nil
}

// Logout 用户登出
func (a *AuthImpl) Logout(ctx context.Context, userID int64) error {
	return a.tokenService.RevokeUserSessions(ctx, userID)
}

// RefreshToken 刷新令牌
func (a *AuthImpl) RefreshToken(ctx context.Context, refreshToken string) (*model.LoginResponse, error) {
	// 验证刷新令牌（使用 refresh_token 字段查询数据库）
	user, err := a.tokenService.ValidateRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, fmt.Errorf("刷新令牌无效: %v", err)
	}

	// 撤销旧的刷新令牌会话（删除旧的 session 记录）
	if err := a.tokenService.RevokeRefreshToken(ctx, refreshToken); err != nil {
		return nil, fmt.Errorf("撤销旧令牌失败: %v", err)
	}

	// 生成新的访问令牌和刷新令牌
	accessToken, newRefreshToken, expiresIn, err := a.tokenService.GenerateToken(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("生成新令牌失败: %v", err)
	}

	return &model.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    expiresIn,
		TokenType:    "Bearer",
		User:         user,
	}, nil
}

// ValidateToken 验证令牌
func (a *AuthImpl) ValidateToken(ctx context.Context, token string) (*model.User, error) {
	return a.tokenService.ValidateToken(ctx, token)
}
