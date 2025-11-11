package services

import (
	"context"
	"encoding/base32"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/securecookie"
	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
)

// TokenService JWT Token 服务接口
type TokenService interface {
	GenerateToken(ctx context.Context, user *model.User) (accessToken, refreshToken string, expiresIn int64, err error)
	ValidateToken(ctx context.Context, tokenString string) (*model.User, error)
	ValidateRefreshToken(ctx context.Context, refreshTokenString string) (*model.User, error)
	RefreshToken(ctx context.Context, refreshToken string) (accessToken, newRefreshToken string, expiresIn int64, err error)
	RevokeToken(ctx context.Context, tokenString string) error
	RevokeRefreshToken(ctx context.Context, refreshTokenString string) error
	RevokeUserSessions(ctx context.Context, userID int64) error
}

// Token JWT Token 结构
type Token struct {
	claims jwt.MapClaims
}

// NewToken 创建新的 Token
func NewToken() *Token {
	return &Token{claims: jwt.MapClaims{}}
}

// IssuingToken 颁发 Token
func (t *Token) IssuingToken(secret string, username string, exp int64) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", fmt.Errorf("token claim is not a MapClaims")
	}

	for k, v := range t.claims {
		claims[k] = v
	}

	if exp > 0 {
		claims["exp"] = float64(exp)
	}

	if username != "" {
		claims["username"] = username
	}

	return token.SignedString([]byte(secret))
}

// Get 获取 claim 值
func (t *Token) Get(key string) string {
	claim, ok := t.claims[key].(string)
	if !ok {
		return ""
	}
	return claim
}

// Set 设置 claim 值
func (t *Token) Set(key, value string) {
	t.claims[key] = value
}

// ParseToken 解析 Token
func ParseToken(tokenString string, secret string) (*Token, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("非法token: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if exp, ok := claims["exp"].(float64); ok {
			if time.Now().Unix() > int64(exp) {
				return nil, fmt.Errorf("token has expired")
			}
		} else {
			return nil, fmt.Errorf("exp claim is missing")
		}

		return &Token{claims: claims}, nil
	}

	return nil, fmt.Errorf("token无效或解析失败")
}

// IsRefresh 检查是否需要刷新
func (t *Token) IsRefresh(threshold int64) bool {
	expTime := int64(t.claims["exp"].(float64))
	curTime := time.Now().Unix()
	return expTime-curTime < threshold
}

// TokenServiceImpl JWT Token 服务实现
type TokenServiceImpl struct {
	db      *store.DB
	users   Users
	rbac    RBAC
	configs Configs
}

// NewTokenService 创建 Token 服务
func NewTokenService(db *store.DB, users Users, rbac RBAC, configs Configs) TokenService {
	return &TokenServiceImpl{
		db:      db,
		users:   users,
		rbac:    rbac,
		configs: configs,
	}
}

// getJWTSecret 获取 JWT 密钥
func (t *TokenServiceImpl) getJWTSecret(ctx context.Context) (string, error) {
	secret, err := t.configs.Get(ctx, JWTSecretKey)
	if err != nil {
		return "", fmt.Errorf("获取JWT密钥失败: %v", err)
	}
	return secret, nil
}

// getAccessTokenExpire 获取访问令牌过期时间
func (t *TokenServiceImpl) getAccessTokenExpire(ctx context.Context) (int64, error) {
	value, err := t.configs.Get(ctx, JWTAccessTokenExpireKey)
	if err != nil {
		return 300, nil // 使用默认值 5分钟
	}

	var expire int64
	if _, err := fmt.Sscanf(value, "%d", &expire); err != nil {
		return 300, nil // 解析失败，使用默认值 5分钟
	}

	return expire, nil
}

// getRefreshTokenExpire 获取刷新令牌过期时间
func (t *TokenServiceImpl) getRefreshTokenExpire(ctx context.Context) (int64, error) {
	value, err := t.configs.Get(ctx, JWTRefreshTokenExpireKey)
	if err != nil {
		return 86400, nil // 使用默认值 24小时
	}

	var expire int64
	if _, err := fmt.Sscanf(value, "%d", &expire); err != nil {
		return 86400, nil // 解析失败，使用默认值 24小时
	}

	return expire, nil
}

// getAccessTokenRefreshThreshold 获取访问令牌刷新阈值
func (t *TokenServiceImpl) getAccessTokenRefreshThreshold(ctx context.Context) (int64, error) {
	value, err := t.configs.Get(ctx, JWTAccessTokenRefreshThresholdKey)
	if err != nil {
		return 300, nil // 使用默认值 5分钟
	}

	var threshold int64
	if _, err := fmt.Sscanf(value, "%d", &threshold); err != nil {
		return 300, nil // 解析失败，使用默认值
	}

	return threshold, nil
}

// GenerateToken 生成访问令牌和刷新令牌
func (t *TokenServiceImpl) GenerateToken(ctx context.Context, user *model.User) (accessToken, refreshToken string, expiresIn int64, err error) {
	secret, err := t.getJWTSecret(ctx)
	if err != nil {
		return "", "", 0, err
	}

	// 生成访问令牌
	accessToken, expiresIn, err = t.generateAccessToken(ctx, user, secret)
	if err != nil {
		return "", "", 0, fmt.Errorf("生成访问令牌失败: %v", err)
	}

	// 生成刷新令牌
	refreshToken, err = t.generateRefreshToken(ctx, user, secret)
	if err != nil {
		return "", "", 0, fmt.Errorf("生成刷新令牌失败: %v", err)
	}

	// 保存会话到数据库
	if err := t.saveSession(ctx, user, accessToken, refreshToken, expiresIn); err != nil {
		return "", "", 0, fmt.Errorf("保存会话失败: %v", err)
	}

	return accessToken, refreshToken, expiresIn, nil
}

// ValidateToken 验证访问令牌
func (t *TokenServiceImpl) ValidateToken(ctx context.Context, tokenString string) (*model.User, error) {
	secret, err := t.getJWTSecret(ctx)
	if err != nil {
		return nil, err
	}

	// 解析 Token
	token, err := ParseToken(tokenString, secret)
	if err != nil {
		return nil, fmt.Errorf("令牌解析失败: %v", err)
	}

	// 获取用户名
	username := token.Get("username")
	if username == "" {
		return nil, fmt.Errorf("令牌中缺少用户名")
	}

	// 从数据库获取用户信息
	user, err := t.users.Find(ctx, &model.UserFindOptions{Username: username})
	if err != nil {
		return nil, fmt.Errorf("用户不存在: %v", err)
	}

	// 检查用户状态
	if !user.Status {
		return nil, fmt.Errorf("用户已被禁用")
	}

	// 验证会话是否有效（使用 access_token 查询）
	if err := t.validateSession(ctx, tokenString); err != nil {
		return nil, fmt.Errorf("会话无效: %v", err)
	}

	return user, nil
}

// ValidateRefreshToken 验证 refresh token
func (t *TokenServiceImpl) ValidateRefreshToken(ctx context.Context, refreshTokenString string) (*model.User, error) {
	secret, err := t.getJWTSecret(ctx)
	if err != nil {
		return nil, err
	}

	// 解析 Refresh Token
	token, err := ParseToken(refreshTokenString, secret)
	if err != nil {
		return nil, fmt.Errorf("刷新令牌解析失败: %v", err)
	}

	// 获取用户名
	username := token.Get("username")
	if username == "" {
		return nil, fmt.Errorf("刷新令牌中缺少用户名")
	}

	// 从数据库获取用户信息
	user, err := t.users.Find(ctx, &model.UserFindOptions{Username: username})
	if err != nil {
		return nil, fmt.Errorf("用户不存在: %v", err)
	}

	// 检查用户状态
	if !user.Status {
		return nil, fmt.Errorf("用户已被禁用")
	}

	// 验证 refresh token 会话是否有效（使用 refresh_token 查询）
	if err := t.validateRefreshTokenSession(ctx, refreshTokenString); err != nil {
		return nil, fmt.Errorf("刷新令牌会话无效: %v", err)
	}

	return user, nil
}

// RefreshToken 刷新访问令牌
func (t *TokenServiceImpl) RefreshToken(ctx context.Context, refreshToken string) (accessToken, newRefreshToken string, expiresIn int64, err error) {
	secret, err := t.getJWTSecret(ctx)
	if err != nil {
		return "", "", 0, err
	}

	// 解析刷新令牌
	token, err := ParseToken(refreshToken, secret)
	if err != nil {
		return "", "", 0, fmt.Errorf("刷新令牌解析失败: %v", err)
	}

	// 获取用户名
	username := token.Get("username")
	if username == "" {
		return "", "", 0, fmt.Errorf("刷新令牌中缺少用户名")
	}

	// 获取用户信息
	user, err := t.users.Find(ctx, &model.UserFindOptions{Username: username})
	if err != nil {
		return "", "", 0, fmt.Errorf("用户不存在: %v", err)
	}

	// 生成新的访问令牌
	accessToken, expiresIn, err = t.generateAccessToken(ctx, user, secret)
	if err != nil {
		return "", "", 0, fmt.Errorf("生成新访问令牌失败: %v", err)
	}

	// 生成新的刷新令牌
	newRefreshToken, err = t.generateRefreshToken(ctx, user, secret)
	if err != nil {
		return "", "", 0, fmt.Errorf("生成新刷新令牌失败: %v", err)
	}

	// 更新会话
	if err := t.updateSession(ctx, user, accessToken, newRefreshToken, expiresIn); err != nil {
		return "", "", 0, fmt.Errorf("更新会话失败: %v", err)
	}

	return accessToken, newRefreshToken, expiresIn, nil
}

// RevokeToken 撤销访问令牌
func (t *TokenServiceImpl) RevokeToken(ctx context.Context, tokenString string) error {
	// 从数据库中删除会话（通过 access_token）
	return t.db.GetDB().WithContext(ctx).Where("access_token = ?", tokenString).Delete(&model.UserSession{}).Error
}

// RevokeRefreshToken 撤销刷新令牌
func (t *TokenServiceImpl) RevokeRefreshToken(ctx context.Context, refreshTokenString string) error {
	// 从数据库中删除会话（通过 refresh_token）
	return t.db.GetDB().WithContext(ctx).Where("refresh_token = ?", refreshTokenString).Delete(&model.UserSession{}).Error
}

// RevokeUserSessions 撤销用户的所有会话
func (t *TokenServiceImpl) RevokeUserSessions(ctx context.Context, userID int64) error {
	// 从数据库中删除用户的所有会话
	return t.db.GetDB().WithContext(ctx).Where("user_id = ?", fmt.Sprintf("%d", userID)).Delete(&model.UserSession{}).Error
}

// generateAccessToken 生成访问令牌
func (t *TokenServiceImpl) generateAccessToken(ctx context.Context, user *model.User, secret string) (string, int64, error) {
	expiresIn, err := t.getAccessTokenExpire(ctx)
	if err != nil {
		return "", 0, fmt.Errorf("获取访问令牌过期时间失败: %v", err)
	}

	expiresAt := time.Now().Add(time.Duration(expiresIn) * time.Second)

	token := NewToken()
	token.Set("user_id", fmt.Sprintf("%d", user.ID))
	token.Set("username", user.Username)
	token.Set("user_source", user.UserSource)
	token.Set("external_id", user.ExternalID)
	token.Set("token_type", "access")

	tokenString, err := token.IssuingToken(secret, user.Username, expiresAt.Unix())
	if err != nil {
		return "", 0, err
	}

	return tokenString, expiresIn, nil
}

// generateRefreshToken 生成刷新令牌
func (t *TokenServiceImpl) generateRefreshToken(ctx context.Context, user *model.User, secret string) (string, error) {
	expireTime, err := t.getRefreshTokenExpire(ctx)
	if err != nil {
		return "", fmt.Errorf("获取刷新令牌过期时间失败: %v", err)
	}

	expiresAt := time.Now().Add(time.Duration(expireTime) * time.Second)

	token := NewToken()
	token.Set("user_id", fmt.Sprintf("%d", user.ID))
	token.Set("username", user.Username)
	token.Set("user_source", user.UserSource)
	token.Set("external_id", user.ExternalID)
	token.Set("token_type", "refresh")

	tokenString, err := token.IssuingToken(secret, user.Username, expiresAt.Unix())
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// saveSession 保存会话到数据库（UPSERT：存在则更新，不存在则创建）
func (t *TokenServiceImpl) saveSession(ctx context.Context, user *model.User, accessToken, refreshToken string, expiresIn int64) error {
	now := time.Now()
	session := &model.UserSession{
		UserID:       fmt.Sprintf("%d", user.ID),
		Username:     user.Username,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    now.Add(time.Duration(expiresIn) * time.Second),
		LastLoginAt:  now,
		IsActive:     true,
		AuthProvider: user.UserSource,
	}

	// 使用 GORM 的 Save 方法实现 UPSERT
	// 如果存在相同 UserID 的记录（根据 uniqueIndex），则更新；否则创建
	return t.db.GetDB().WithContext(ctx).
		Where("user_id = ?", session.UserID).
		Assign(map[string]interface{}{
			"username":      session.Username,
			"access_token":  session.AccessToken,
			"refresh_token": session.RefreshToken,
			"expires_at":    session.ExpiresAt,
			"last_login_at": session.LastLoginAt,
			"is_active":     session.IsActive,
			"auth_provider": session.AuthProvider,
			"updated_at":    now.Unix(),
		}).
		FirstOrCreate(session).Error
}

// updateSession 更新会话
func (t *TokenServiceImpl) updateSession(ctx context.Context, user *model.User, accessToken, refreshToken string, expiresIn int64) error {
	return t.db.GetDB().WithContext(ctx).Where("username = ? AND is_active = ?", user.Username, true).
		Updates(&model.UserSession{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			ExpiresAt:    time.Now().Add(time.Duration(expiresIn) * time.Second),
		}).Error
}

// validateSession 验证会话是否有效
func (t *TokenServiceImpl) validateSession(ctx context.Context, accessToken string) error {
	var session model.UserSession
	err := t.db.GetDB().WithContext(ctx).Where("access_token = ? AND is_active = ?", accessToken, true).First(&session).Error
	if err != nil {
		return fmt.Errorf("会话不存在或已失效")
	}

	if time.Now().After(session.ExpiresAt) {
		return fmt.Errorf("会话已过期")
	}

	return nil
}

// validateRefreshTokenSession 验证 refresh token 会话
func (t *TokenServiceImpl) validateRefreshTokenSession(ctx context.Context, refreshToken string) error {
	var session model.UserSession
	err := t.db.GetDB().WithContext(ctx).Where("refresh_token = ? AND is_active = ?", refreshToken, true).First(&session).Error
	if err != nil {
		return fmt.Errorf("刷新令牌会话不存在或已失效")
	}

	// 注意：refresh_token 的过期时间由 JWT 本身控制
	// 这里只验证会话是否存在且活跃，JWT 的过期验证在 ParseToken 时完成
	return nil
}

// InitJWTConfig 初始化 JWT 相关配置
func InitJWTConfig(configs Configs) error {
	ctx := context.Background()

	// JWT 配置列表
	jwtConfigs := []*model.SysConfig{
		{
			ConfigKey:    JWTSecretKey,
			ConfigName:   "JWT密钥",
			ConfigValue:  base32.StdEncoding.EncodeToString(securecookie.GenerateRandomKey(32)),
			ConfigType:   model.ConfigTypeString,
			Category:     model.CategorySystem,
			IsSystem:     true,
			IsPublic:     false,
			IsEncrypted:  true,
			Description:  "JWT签名密钥",
			DefaultValue: "",
		},
		{
			ConfigKey:    JWTAccessTokenExpireKey,
			ConfigName:   "访问令牌过期时间",
			ConfigValue:  "3000",
			ConfigType:   model.ConfigTypeInt,
			Category:     model.CategorySystem,
			IsSystem:     true,
			IsPublic:     false,
			IsEncrypted:  false,
			Description:  "访问令牌过期时间（秒）",
			DefaultValue: "3000",
		},
		{
			ConfigKey:    JWTRefreshTokenExpireKey,
			ConfigName:   "刷新令牌过期时间",
			ConfigValue:  "86400",
			ConfigType:   model.ConfigTypeInt,
			Category:     model.CategorySystem,
			IsSystem:     true,
			IsPublic:     false,
			IsEncrypted:  false,
			Description:  "刷新令牌过期时间（秒）",
			DefaultValue: "86400",
		},
		{
			ConfigKey:    JWTAccessTokenRefreshThresholdKey,
			ConfigName:   "访问令牌刷新阈值",
			ConfigValue:  "60",
			ConfigType:   model.ConfigTypeInt,
			Category:     model.CategorySystem,
			IsSystem:     true,
			IsPublic:     false,
			IsEncrypted:  false,
			Description:  "访问令牌刷新阈值（秒）",
			DefaultValue: "60",
		},
	}

	// 批量设置配置，如果已存在则跳过
	for _, config := range jwtConfigs {
		_, err := configs.Get(ctx, config.ConfigKey)
		if err == nil {
			// 配置已存在，跳过
			continue
		}

		if err := configs.Set(ctx, config); err != nil {
			return fmt.Errorf("设置JWT配置失败 [%s]: %v", config.ConfigKey, err)
		}
	}

	return nil
}
