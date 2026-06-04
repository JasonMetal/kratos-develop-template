//go:build integration

package integration

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/JasonMetal/kratos-develop-template/internal/conf"
	rsapkg "github.com/JasonMetal/kratos-develop-template/internal/pkg/rsa"

	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
)

const (
	kafkaBroker  = "127.0.0.1:9092"
	rabbitMQAddr = "127.0.0.1:5672"
)

var (
	infraOnce sync.Once
	infraOK   bool
	infraMsg  string
)

// RequireInfra skips when brokers are down. Set INTEGRATION_WAIT=1 to poll up to 90s (after compose up).
func RequireInfra(t *testing.T) {
	t.Helper()
	if os.Getenv("INTEGRATION_SKIP") == "1" {
		t.Skip("INTEGRATION_SKIP=1")
	}

	infraOnce.Do(func() {
		if os.Getenv("INTEGRATION_WAIT") == "1" {
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			defer cancel()
			if err := waitForTCP(ctx, kafkaBroker); err != nil {
				infraMsg = fmt.Sprintf("kafka not ready at %s: %v", kafkaBroker, err)
				return
			}
			if err := waitForTCP(ctx, rabbitMQAddr); err != nil {
				infraMsg = fmt.Sprintf("rabbitmq not ready at %s: %v", rabbitMQAddr, err)
				return
			}
			infraOK = true
			return
		}

		if !portOpen(kafkaBroker, 2*time.Second) {
			infraMsg = fmt.Sprintf("kafka not reachable at %s (start Docker: docker compose -f docker-compose.integration.yml up -d)", kafkaBroker)
			return
		}
		if !portOpen(rabbitMQAddr, 2*time.Second) {
			infraMsg = fmt.Sprintf("rabbitmq not reachable at %s", rabbitMQAddr)
			return
		}
		infraOK = true
	})

	if !infraOK {
		t.Skip(infraMsg)
	}
}

func portOpen(addr string, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func waitForTCP(ctx context.Context, addr string) error {
	d := net.Dialer{Timeout: 3 * time.Second}
	for {
		conn, err := d.DialContext(ctx, "tcp", addr)
		if err == nil {
			conn.Close()
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%w (last: %v)", ctx.Err(), err)
		case <-time.After(2 * time.Second):
		}
	}
}

// LoadIntegrationData loads config/integration (kafka & rabbitmq enabled: true).
func LoadIntegrationData(t *testing.T) *conf.Data {
	t.Helper()
	path := os.Getenv("INTEGRATION_CONF")
	if path == "" {
		path = "../../config/integration"
	}
	c := config.New(config.WithSource(file.NewSource(path)))
	t.Cleanup(func() { _ = c.Close() })
	if err := c.Load(); err != nil {
		t.Fatalf("load config: %v", err)
	}
	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		t.Fatalf("scan config: %v", err)
	}
	if bc.Data == nil {
		t.Fatal("data section missing in integration config")
	}
	if !bc.Data.Kafka.GetEnabled() || !bc.Data.Rabbitmq.GetEnabled() {
		t.Fatal("integration config must enable kafka and rabbitmq (enabled: true)")
	}
	return bc.Data
}

func uniqueSuffix() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// ChdirRepoRoot moves to the module root when tests run from cmd/server etc.
func ChdirRepoRoot(t *testing.T) {
	t.Helper()
	if _, err := os.Stat("go.mod"); err == nil {
		return
	}
	if _, err := os.Stat("../../go.mod"); err == nil {
		if err := os.Chdir("../.."); err != nil {
			t.Fatal(err)
		}
	}
}

// EnsureIntegrationCerts creates config/certs/*.pem when missing (gitignored).
func EnsureIntegrationCerts(t *testing.T) {
	t.Helper()
	ChdirRepoRoot(t)
	dir := filepath.Join("config", "certs")
	priv := filepath.Join(dir, "privateKey.pem")
	pub := filepath.Join(dir, "publicKey.pem")
	if fileExists(priv) && fileExists(pub) {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	privPEM, pubPEM, err := rsapkg.GenerateKeyPair(2048)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(priv, privPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pub, pubPEM, 0o644); err != nil {
		t.Fatal(err)
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// LoadIntegrationBootstrap loads the full integration bootstrap config.
func LoadIntegrationBootstrap(t *testing.T) *conf.Bootstrap {
	t.Helper()
	path := os.Getenv("INTEGRATION_CONF")
	if path == "" {
		path = "../../config/integration"
	}
	c := config.New(config.WithSource(file.NewSource(path)))
	t.Cleanup(func() { _ = c.Close() })
	if err := c.Load(); err != nil {
		t.Fatalf("load config: %v", err)
	}
	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		t.Fatalf("scan config: %v", err)
	}
	return &bc
}
