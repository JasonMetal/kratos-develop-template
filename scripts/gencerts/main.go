// Command gencerts writes config/certs/*.pem for local and integration tests.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	rsapkg "github.com/JasonMetal/kratos-develop-template/internal/pkg/rsa"
)

func main() {
	dir := filepath.Join("config", "certs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	priv, pub, err := rsapkg.GenerateKeyPair(2048)
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "privateKey.pem"), priv, 0o600); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "publicKey.pem"), pub, 0o644); err != nil {
		panic(err)
	}
	fmt.Println("wrote config/certs/privateKey.pem and publicKey.pem")
}
