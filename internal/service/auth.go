package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	pb "github.com/JasonMetal/kratos-develop-template/api/auth/v1"
	"github.com/JasonMetal/kratos-develop-template/internal/biz"
	"github.com/JasonMetal/kratos-develop-template/internal/conf"
)

type AuthService struct {
	pb.UnimplementedAuthServer
	uc       *biz.AuthUsecase
	httpBase string
}

func NewAuthService(uc *biz.AuthUsecase, srv *conf.Server) *AuthService {
	base := "http://127.0.0.1:8989"
	if srv != nil && srv.Http != nil && srv.Http.Addr != "" {
		base = listenAddrToHTTPBase(srv.Http.Addr)
	}
	return &AuthService{uc: uc, httpBase: base}
}

func (s *AuthService) VerifyToken(ctx context.Context, req *pb.VerifyTokenRequest) (*pb.VerifyTokenReply, error) {
	result, err := s.uc.VerifyToken(ctx, req.Token)
	if err != nil {
		return nil, err
	}
	return &pb.VerifyTokenReply{
		Id:          result.ID,
		Description: result.Description,
		Result:      result.Result,
		NowTime:     result.NowTime,
	}, nil
}

func (s *AuthService) TestAuth(ctx context.Context, req *pb.TestAuthRequest) (*pb.TestAuthReply, error) {
	authURL := s.buildVerifyURL(req.DomainMark, req.Token)
	resp, err := http.Get(authURL)
	if err != nil {
		return &pb.TestAuthReply{Message: "authorization failed: " + err.Error()}, nil
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if len(body) > 0 {
		var envelope struct {
			Code int32 `json:"code"`
			Data struct {
				Result bool `json:"result"`
			} `json:"data"`
		}
		if json.Unmarshal(body, &envelope) == nil && envelope.Data.Result {
			return &pb.TestAuthReply{Message: "token is right!!!"}, nil
		}
	}

	result, err := s.uc.VerifyToken(ctx, req.Token)
	if err != nil {
		return nil, err
	}
	if !result.Result {
		return &pb.TestAuthReply{Message: "authorization failed"}, nil
	}
	return &pb.TestAuthReply{Message: "token is right!!!"}, nil
}

func (s *AuthService) buildVerifyURL(domainMark, token string) string {
	mark := strings.Trim(strings.TrimSpace(domainMark), "/")
	path := "/auth/" + url.PathEscape(token) + "/xxx"
	if mark != "" {
		path = "/" + mark + path
	}
	return s.httpBase + path
}

// HTTPBase exposes the derived base URL for tests.
func (s *AuthService) HTTPBase() string {
	return s.httpBase
}

// BuildVerifyURLForTest exposes URL construction for unit tests.
func (s *AuthService) BuildVerifyURLForTest(domainMark, token string) string {
	return s.buildVerifyURL(domainMark, token)
}
