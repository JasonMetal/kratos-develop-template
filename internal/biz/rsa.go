package biz

import (
	"archive/zip"
	"context"
	"io"
	"os"
	"path/filepath"

	"github.com/JasonMetal/kratos-develop-template/internal/conf"
	rsapkg "github.com/JasonMetal/kratos-develop-template/internal/pkg/rsa"
)

// RsaUsecase generates and packages RSA key files.
type RsaUsecase struct {
	certsDir string
	keyBits  int
}

// NewRsaUsecase creates RsaUsecase from config.
func NewRsaUsecase(app *conf.App) *RsaUsecase {
	if app == nil || app.Rsa == nil {
		return &RsaUsecase{certsDir: "config/certs", keyBits: 2048}
	}
	bits := int(app.Rsa.KeyBits)
	if bits <= 0 {
		bits = 2048
	}
	dir := app.Rsa.CertsDir
	if dir == "" {
		dir = "config/certs"
	}
	return &RsaUsecase{certsDir: dir, keyBits: bits}
}

// GenerateAndZip writes private/public PEM and returns zip path.
func (uc *RsaUsecase) GenerateAndZip(ctx context.Context) (zipPath string, err error) {
	if err := os.MkdirAll(uc.certsDir, 0o755); err != nil {
		return "", err
	}
	priv, pub, err := rsapkg.GenerateKeyPair(uc.keyBits)
	if err != nil {
		return "", err
	}
	privPath := filepath.Join(uc.certsDir, "privateKey.pem")
	pubPath := filepath.Join(uc.certsDir, "publicKey.pem")
	zipPath = filepath.Join(uc.certsDir, "certs.zip")

	if err := os.WriteFile(privPath, priv, 0o600); err != nil {
		return "", err
	}
	if err := os.WriteFile(pubPath, pub, 0o644); err != nil {
		return "", err
	}
	if err := zipFiles(zipPath, privPath, pubPath); err != nil {
		return "", err
	}
	return zipPath, nil
}

// LatestZipPath returns the first .zip file in certs dir.
func (uc *RsaUsecase) LatestZipPath() (string, error) {
	entries, err := os.ReadDir(uc.certsDir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".zip" {
			return filepath.Join(uc.certsDir, e.Name()), nil
		}
	}
	return filepath.Join(uc.certsDir, "certs.zip"), nil
}

func zipFiles(dest string, files ...string) error {
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()

	zw := zip.NewWriter(out)
	defer zw.Close()

	for _, f := range files {
		if err := addFileToZip(zw, f); err != nil {
			return err
		}
	}
	return nil
}

func addFileToZip(zw *zip.Writer, filename string) error {
	src, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer src.Close()

	info, err := src.Stat()
	if err != nil {
		return err
	}
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Name = filepath.Base(filename)
	w, err := zw.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, src)
	return err
}
