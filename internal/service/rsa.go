package service

import (
	"context"

	pb "github.com/JasonMetal/kratos-develop-template/api/rsa/v1"
	"github.com/JasonMetal/kratos-develop-template/internal/biz"
)

type RsaService struct {
	pb.UnimplementedRsaServer
	uc *biz.RsaUsecase
}

func NewRsaService(uc *biz.RsaUsecase) *RsaService {
	return &RsaService{uc: uc}
}

func (s *RsaService) GenerateKeys(ctx context.Context, _ *pb.GenerateKeysRequest) (*pb.GenerateKeysReply, error) {
	zipPath, err := s.uc.GenerateAndZip(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.GenerateKeysReply{
		Message: "打包完成!!!",
		ZipPath: zipPath,
	}, nil
}

// ZipPath returns latest zip for HTTP download handler.
func (s *RsaService) ZipPath() (string, error) {
	return s.uc.LatestZipPath()
}
