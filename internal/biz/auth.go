package biz

import (
	"context"
	"os"
	"time"

	"github.com/JasonMetal/kratos-develop-template/internal/conf"
	rsapkg "github.com/JasonMetal/kratos-develop-template/internal/pkg/rsa"
)

// AuthCheckResult is the token verification payload (gin RespCheckData).
type AuthCheckResult struct {
	ID          uint32
	Description string
	Result      bool
	NowTime     int64
}

// AuthUsecase handles RSA token verification.
type AuthUsecase struct {
	domainMark string
	authToken  string
	privatePEM []byte
	publicPEM  []byte
}

// NewAuthUsecase loads auth settings and PEM keys from config paths.
func NewAuthUsecase(app *conf.App) (*AuthUsecase, error) {
	if app == nil || app.Auth == nil {
		return &AuthUsecase{}, nil
	}
	ac := app.Auth
	uc := &AuthUsecase{
		domainMark: ac.DomainMark,
		authToken:  ac.AuthToken,
	}
	if ac.PrivateKeyPath != "" {
		b, err := os.ReadFile(ac.PrivateKeyPath)
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		uc.privatePEM = b
	}
	if ac.PublicKeyPath != "" {
		b, err := os.ReadFile(ac.PublicKeyPath)
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		uc.publicPEM = b
	}
	return uc, nil
}

// VerifyToken validates token and performs encrypt/decrypt round-trip like gin authLogic.
func (uc *AuthUsecase) VerifyToken(ctx context.Context, token string) (*AuthCheckResult, error) {
	now := time.Now().UnixMilli()
	res := &AuthCheckResult{NowTime: now, Description: "验证失败�?}

	if token != uc.authToken {
		return res, nil
	}
	if len(uc.privatePEM) == 0 || len(uc.publicPEM) == 0 {
		res.Description = "密钥文件未配置或不存�?
		return res, nil
	}

	data := []byte(uc.authToken)
	ciphertext, err := rsapkg.Encrypt(data, uc.publicPEM)
	if err != nil {
		return nil, err
	}
	plain, err := rsapkg.Decrypt(ciphertext, uc.privatePEM)
	if err != nil {
		res.Description = "抱歉，解密失败，无法通过验证！！�?
		return res, nil
	}
	if string(plain) == uc.authToken {
		res.Result = true
		res.Description = "恭喜Token验证成功�?
	}
	return res, nil
}

// DomainMark returns configured domain path prefix.
func (uc *AuthUsecase) DomainMark() string {
	return uc.domainMark
}
