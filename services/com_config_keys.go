package services

// 系统配置键常量
const (
	// 系统基础配置
	SystemNameKey    = "system_name"
	SystemVersionKey = "system_version"

	// RSA 加密配置
	RSAPublicKeyKey  = "rsa_public_key"
	RSAPrivateKeyKey = "rsa_private_key"

	// 认证配置
	AuthLDAPKey = "auth_ldap"

	// JWT 配置
	JWTSecretKey                      = "jwt_secret"
	JWTAccessTokenExpireKey           = "jwt_access_token_expire"
	JWTRefreshTokenExpireKey          = "jwt_refresh_token_expire"
	JWTAccessTokenRefreshThresholdKey = "jwt_access_token_refresh_threshold"
)

// PreloadConfigKeys 需要预加载的配置键列表
var PreloadConfigKeys = []string{
	SystemNameKey,
	SystemVersionKey,
	RSAPublicKeyKey,
	RSAPrivateKeyKey,
	AuthLDAPKey,
	JWTSecretKey,
	JWTAccessTokenExpireKey,
	JWTRefreshTokenExpireKey,
	JWTAccessTokenRefreshThresholdKey,
}
