package confpath

import "path/filepath"

// Resolve picks the config directory (Gin -e local|prod parity via -conf or -e).
func Resolve(confDir, env string) string {
	if env != "" {
		return filepath.Join("config", env)
	}
	if confDir == "" {
		return "./config"
	}
	return confDir
}
