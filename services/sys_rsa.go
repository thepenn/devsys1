package services

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"sync"

	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
)

const (
	RsaPublicKeyConfig  = "rsa_public_key"
	RsaPrivateKeyConfig = "rsa_private_key"
	RsaKeySize          = 2048
)

type RSAService interface {
	Init() error

	InitKeys(ctx context.Context) error
	GetPublicKey() []byte
	GetPrivateKey() []byte
	IsInitialized() bool

	// 加解密
	Encrypt(plaintext string) (string, error)
	Decrypt(ciphertext string) (string, error)
}

type RsaService struct {
	db         *store.DB
	configs    Configs
	publicKey  []byte
	privateKey []byte
	mu         sync.RWMutex
	inited     bool
}

func NewRsaService(db *store.DB, configs Configs) RSAService {
	return &RsaService{
		db:      db,
		configs: configs,
	}
}

func (r *RsaService) Init() error {
	ctx := context.Background()
	return r.InitKeys(ctx)
}

func (r *RsaService) InitKeys(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if err := r.loadKeysFromConfig(ctx); err != nil {
		if err := r.generateKeys(); err != nil {
			return fmt.Errorf("生成RSA密钥失败: %v", err)
		}
		if err := r.saveKeysToConfig(ctx); err != nil {
			return err
		}
	}
	r.inited = true

	return nil
}

func (r *RsaService) loadKeysFromConfig(ctx context.Context) error {
	if r.configs == nil {
		return fmt.Errorf("配置服务未初始化")
	}

	publicKeyStr, err := r.configs.Get(ctx, RsaPublicKeyConfig)
	if err != nil {
		return fmt.Errorf("加载RSA公钥配置失败: %v", err)
	}

	privateKeyStr, err := r.configs.Get(ctx, RsaPrivateKeyConfig)
	if err != nil {
		return fmt.Errorf("加载RSA私钥配置失败: %v", err)
	}

	if publicKeyStr == "" || privateKeyStr == "" {
		return fmt.Errorf("RSA密钥配置为空")
	}

	r.publicKey = []byte(publicKeyStr)
	r.privateKey = []byte(privateKeyStr)

	return nil
}

func (r *RsaService) saveKeysToConfig(ctx context.Context) error {
	if r.configs == nil {
		return fmt.Errorf("配置服务未初始化")
	}

	// 保存公钥
	publicKeyConfig := &model.SysConfig{
		ConfigKey:   RsaPublicKeyConfig,
		ConfigName:  "RSA公钥",
		ConfigValue: string(r.publicKey),
		ConfigType:  model.ConfigTypeSecret,
		Category:    model.CategorySystem,
		IsPublic:    false,
		Description: "用于前后端密码传输加密的RSA公钥",
	}
	if err := r.configs.Set(ctx, publicKeyConfig); err != nil {
		return fmt.Errorf("保存RSA公钥配置失败: %v", err)
	}

	// 保存私钥
	privateKeyConfig := &model.SysConfig{
		ConfigKey:   RsaPrivateKeyConfig,
		ConfigName:  "RSA私钥",
		ConfigValue: string(r.privateKey),
		ConfigType:  model.ConfigTypeSecret,
		Category:    model.CategorySystem,
		IsPublic:    false,
		Description: "用于前后端密码传输解密的RSA私钥",
	}
	if err := r.configs.Set(ctx, privateKeyConfig); err != nil {
		return fmt.Errorf("保存RSA私钥配置失败: %v", err)
	}

	return nil
}

func (r *RsaService) generateKeys() error {
	privateKey, err := rsa.GenerateKey(rand.Reader, RsaKeySize)
	if err != nil {
		return fmt.Errorf("生成RSA私钥失败: %v", err)
	}

	privateKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}
	r.privateKey = pem.EncodeToMemory(privateKeyPEM)

	publicKeyPKIX, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return fmt.Errorf("编码RSA公钥失败: %v", err)
	}

	publicKeyPEM := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyPKIX,
	}
	r.publicKey = pem.EncodeToMemory(publicKeyPEM)

	return nil
}

func (r *RsaService) GetPublicKey() []byte {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.publicKey
}

func (r *RsaService) GetPrivateKey() []byte {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.privateKey
}

func (r *RsaService) IsInitialized() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.inited
}

// Encrypt 通用加密方法
func (r *RsaService) Encrypt(plaintext string) (string, error) {
	if !r.IsInitialized() {
		return "", fmt.Errorf("RSA服务未初始化")
	}
	return r.encryptPassword(plaintext, r.GetPublicKey())
}

// Decrypt 通用解密方法
func (r *RsaService) Decrypt(ciphertext string) (string, error) {
	if !r.IsInitialized() {
		return "", fmt.Errorf("RSA服务未初始化")
	}
	return r.decryptPassword(ciphertext, r.GetPrivateKey())
}

func (r *RsaService) rsaEncrypt(data, publicKeyPEM []byte) ([]byte, error) {
	var res []byte

	block, _ := pem.Decode(publicKeyPEM)
	if block == nil {
		return res, fmt.Errorf("无法加密, 公钥可能不正确")
	}

	keyInit, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return res, fmt.Errorf("无法加密, 公钥可能不正确, %v", err)
	}

	pubKey := keyInit.(*rsa.PublicKey)
	res, err = rsa.EncryptPKCS1v15(rand.Reader, pubKey, data)
	if err != nil {
		return res, fmt.Errorf("无法加密, 公钥可能不正确, %v", err)
	}

	return []byte(r.encodeToBase64(string(res))), nil
}

func (r *RsaService) rsaDecrypt(base64Data, privateKeyPEM []byte) ([]byte, error) {
	var res []byte
	data := []byte(r.decodeFromBase64(string(base64Data)))

	block, _ := pem.Decode(privateKeyPEM)
	if block == nil {
		return res, fmt.Errorf("无法解密, 私钥可能不正确,解析私钥失败")
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return res, fmt.Errorf("无法解密, 私钥可能不正确,解析PKCS失败 %v", err)
	}

	res, err = rsa.DecryptPKCS1v15(nil, privateKey, data)
	if err != nil {
		return res, fmt.Errorf("无法解密, 私钥可能不正确,解密PKCS1v15失败 %v", err)
	}

	return res, nil
}

func (r *RsaService) encodeToBase64(str string) string {
	return base64.StdEncoding.EncodeToString([]byte(str))
}

func (r *RsaService) decodeFromBase64(str string) string {
	decodeBytes, _ := base64.StdEncoding.DecodeString(str)
	return string(decodeBytes)
}

func (r *RsaService) encryptPassword(password string, publicKeyPEM []byte) (string, error) {
	if password == "" {
		return "", nil
	}

	encrypted, err := r.rsaEncrypt([]byte(password), publicKeyPEM)
	if err != nil {
		return "", err
	}

	return string(encrypted), nil
}

func (r *RsaService) decryptPassword(encryptedPassword string, privateKeyPEM []byte) (string, error) {
	if encryptedPassword == "" {
		return "", nil
	}

	decrypted, err := r.rsaDecrypt([]byte(encryptedPassword), privateKeyPEM)
	if err != nil {
		return "", err
	}

	return string(decrypted), nil
}
