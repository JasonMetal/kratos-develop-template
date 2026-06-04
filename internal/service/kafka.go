package service

import (
	"context"
	"encoding/json"

	pb "github.com/JasonMetal/kratos-develop-template/api/kafka/v1"
	"github.com/JasonMetal/kratos-develop-template/internal/biz"
)

type KafkaService struct {
	pb.UnimplementedKafkaServer

	uc *biz.KafkaUseCase
}

func NewKafkaService(uc *biz.KafkaUseCase) *KafkaService {
	return &KafkaService{uc: uc}
}

func (s *KafkaService) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.SendMessageReply, error) {
	if err := s.uc.SendMessage(ctx, req.Topic, req.Message); err != nil {
		return nil, mapKafkaErr(err)
	}
	return &pb.SendMessageReply{Success: true}, nil
}

func (s *KafkaService) SendJSON(ctx context.Context, req *pb.SendJSONRequest) (*pb.SendJSONReply, error) {
	var data interface{}
	if err := json.Unmarshal([]byte(req.Data), &data); err != nil {
		return nil, err
	}
	if err := s.uc.SendJSON(ctx, req.Topic, data); err != nil {
		return nil, mapKafkaErr(err)
	}
	return &pb.SendJSONReply{Success: true}, nil
}

func (s *KafkaService) FetchMessages(ctx context.Context, req *pb.FetchMessagesRequest) (*pb.FetchMessagesReply, error) {
	result, err := s.uc.FetchMessages(ctx, req.Topic, req.Partition, req.Offset, int(req.Limit), int(req.Page))
	if err != nil {
		return nil, mapKafkaErr(err)
	}

	messages := make([]*pb.KafkaMessage, len(result.Messages))
	for i, msg := range result.Messages {
		messages[i] = &pb.KafkaMessage{
			Topic:     msg.Topic,
			Partition: msg.Partition,
			Offset:    msg.Offset,
			Key:       msg.Key,
			Value:     msg.Value,
			Timestamp: msg.Timestamp.Unix(),
		}
	}

	return &pb.FetchMessagesReply{
		Messages:  messages,
		Topic:     result.Topic,
		Partition: result.Partition,
		Pagination: &pb.Pagination{
			Total:    result.Pagination.Total,
			Page:     int32(result.Pagination.Page),
			LastPage: int32(result.Pagination.LastPage),
		},
	}, nil
}

func (s *KafkaService) GetTopicInfo(ctx context.Context, req *pb.GetTopicInfoRequest) (*pb.GetTopicInfoReply, error) {
	info, err := s.uc.GetTopicInfo(ctx, req.Topic)
	if err != nil {
		return nil, mapKafkaErr(err)
	}

	partitions := make([]*pb.PartitionInfo, len(info.Partitions))
	for i, p := range info.Partitions {
		partitions[i] = &pb.PartitionInfo{
			Partition:    p.Partition,
			OldestOffset: p.OldestOffset,
			NewestOffset: p.NewestOffset,
			MessageCount: p.MessageCount,
		}
	}

	return &pb.GetTopicInfoReply{
		Topic:      info.Topic,
		Partitions: partitions,
	}, nil
}
