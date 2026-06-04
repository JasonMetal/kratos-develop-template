package server

import (
	"strings"

	authpb "github.com/JasonMetal/kratos-develop-template/api/auth/v1"
	rsapb "github.com/JasonMetal/kratos-develop-template/api/rsa/v1"
	"github.com/JasonMetal/kratos-develop-template/internal/service"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

// RegisterDomainMarkRoutes registers Gin-compatible paths: /{domain_mark}/auth/... and /{domain_mark}/rsa/...
// When domain_mark is empty, proto-registered routes at /auth/... and /rsa/... are used instead.
func RegisterDomainMarkRoutes(srv *khttp.Server, domainMark string, auth *service.AuthService, rsa *service.RsaService) {
	mark := strings.Trim(strings.TrimSpace(domainMark), "/")
	if mark == "" || auth == nil {
		return
	}
	prefix := "/" + mark

	r := srv.Route(prefix)
	r.GET("/auth/{token}/{action}", func(ctx khttp.Context) error {
		var in authpb.VerifyTokenRequest
		if err := ctx.BindVars(&in); err != nil {
			return err
		}
		in.DomainMark = mark
		reply, err := auth.VerifyToken(ctx, &in)
		if err != nil {
			return err
		}
		return ctx.Result(200, reply)
	})
	r.GET("/auth/test-auth", func(ctx khttp.Context) error {
		token := ctx.Query().Get("token")
		reply, err := auth.TestAuth(ctx, &authpb.TestAuthRequest{DomainMark: mark, Token: token})
		if err != nil {
			return err
		}
		return ctx.Result(200, reply)
	})
	r.GET("/rsa/gen", func(ctx khttp.Context) error {
		reply, err := rsa.GenerateKeys(ctx, &rsapb.GenerateKeysRequest{DomainMark: mark})
		if err != nil {
			return err
		}
		return ctx.Result(200, reply)
	})
	r.GET("/rsa/download", func(ctx khttp.Context) error {
		return serveRsaZip(ctx, rsa)
	})
}
