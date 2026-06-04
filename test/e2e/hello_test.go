package e2e_test

import (
	"context"
	"testing"

	pb "github.com/JasonMetal/kratos-develop-template/api/hello/v1"
	"github.com/JasonMetal/kratos-develop-template/internal/biz"
	"github.com/JasonMetal/kratos-develop-template/internal/service"
)

type stubSiteRepo struct{}

func (stubSiteRepo) GetSite(ctx context.Context, name string) (*biz.Site, error) {
	return &biz.Site{Name: name, URL: "http://example.com"}, nil
}
func (stubSiteRepo) SaveSite(ctx context.Context, site *biz.Site) error { return nil }

func TestHelloService(t *testing.T) {
	uc := biz.NewSiteUseCase(stubSiteRepo{})
	svc := service.NewHelloService(uc)

	reply, err := svc.Hello(context.Background(), &pb.HelloRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if reply.Message != "hello world" {
		t.Fatalf("unexpected message: %s", reply.Message)
	}
}
