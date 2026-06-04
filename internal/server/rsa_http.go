package server

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/JasonMetal/kratos-develop-template/internal/service"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

// RegisterRsaDownload registers binary zip download (bypasses JSON response encoder).
func RegisterRsaDownload(srv *khttp.Server, rsaSvc *service.RsaService) {
	if rsaSvc == nil {
		return
	}
	srv.Route("/").GET("/rsa/download", func(ctx khttp.Context) error {
		return serveRsaZip(ctx, rsaSvc)
	})
}

func serveRsaZip(ctx khttp.Context, rsaSvc *service.RsaService) error {
	zipPath, err := rsaSvc.ZipPath()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(zipPath)
	if err != nil {
		return err
	}
	w := ctx.Response()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filepath.Base(zipPath)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
	return nil
}
