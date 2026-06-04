package biz

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/JasonMetal/kratos-develop-template/internal/conf"
	rsapkg "github.com/JasonMetal/kratos-develop-template/internal/pkg/rsa"
)

func TestAuthUsecase_VerifyToken(t *testing.T) {
	dir := t.TempDir()
	priv, pub, err := rsapkg.GenerateKeyPair(2048)
	if err != nil {
		t.Fatal(err)
	}
	privPath := filepath.Join(dir, "privateKey.pem")
	pubPath := filepath.Join(dir, "publicKey.pem")
	if err := os.WriteFile(privPath, priv, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pubPath, pub, 0o644); err != nil {
		t.Fatal(err)
	}

	uc, err := NewAuthUsecase(&conf.App{Auth: &conf.Auth{
		AuthToken:      "test-token",
		PrivateKeyPath: privPath,
		PublicKeyPath:  pubPath,
	}})
	if err != nil {
		t.Fatal(err)
	}

	ok, err := uc.VerifyToken(context.Background(), "test-token")
	if err != nil {
		t.Fatal(err)
	}
	if !ok.Result {
		t.Fatalf("expected success, got %+v", ok)
	}

	bad, err := uc.VerifyToken(context.Background(), "wrong")
	if err != nil {
		t.Fatal(err)
	}
	if bad.Result {
		t.Fatal("expected failure for wrong token")
	}
}
