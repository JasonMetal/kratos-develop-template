package service

import (
	"context"

	pb "github.com/JasonMetal/kratos-develop-template/api/hello/v1"
	"github.com/JasonMetal/kratos-develop-template/internal/biz"
)

type HelloService struct {
	pb.UnimplementedHelloServer

	uc *biz.SiteUseCase
}

func NewHelloService(uc *biz.SiteUseCase) *HelloService {
	return &HelloService{uc: uc}
}

func (s *HelloService) Hello(ctx context.Context, _ *pb.HelloRequest) (*pb.HelloReply, error) {
	return &pb.HelloReply{
		Message: "hello world",
	}, nil
}
