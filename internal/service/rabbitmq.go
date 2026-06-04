package service

import (
	"context"
	"encoding/json"

	pb "github.com/JasonMetal/kratos-develop-template/api/rabbitmq/v1"
	"github.com/JasonMetal/kratos-develop-template/internal/biz"

)

type RabbitMQService struct {
	pb.UnimplementedRabbitMQServer
	uc *biz.RabbitMQUseCase
}

func NewRabbitMQService(uc *biz.RabbitMQUseCase) *RabbitMQService {
	return &RabbitMQService{uc: uc}
}

func (s *RabbitMQService) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.SendMessageReply, error) {
	if err := s.uc.SendMessage(ctx, req.QueueName, req.Message); err != nil {
		return nil, mapRabbitMQErr(err)
	}
	return &pb.SendMessageReply{Success: true}, nil
}

func (s *RabbitMQService) SendJSON(ctx context.Context, req *pb.SendJSONRequest) (*pb.SendJSONReply, error) {
	var data interface{}
	if err := json.Unmarshal([]byte(req.Data), &data); err != nil {
		return nil, biz.ErrBadRequest
	}
	if err := s.uc.SendJSON(ctx, req.QueueName, data); err != nil {
		return nil, mapRabbitMQErr(err)
	}
	return &pb.SendJSONReply{Success: true}, nil
}

func (s *RabbitMQService) SendToExchange(ctx context.Context, req *pb.SendToExchangeRequest) (*pb.SendToExchangeReply, error) {
	if err := s.uc.SendToExchange(ctx, req.ExchangeName, req.ExchangeType, req.RoutingKey, req.Message); err != nil {
		return nil, mapRabbitMQErr(err)
	}
	return &pb.SendToExchangeReply{Success: true}, nil
}

func (s *RabbitMQService) SendFanout(ctx context.Context, req *pb.SendFanoutRequest) (*pb.SendFanoutReply, error) {
	if err := s.uc.SendToExchange(ctx, req.ExchangeName, "fanout", "", req.Message); err != nil {
		return nil, mapRabbitMQErr(err)
	}
	return &pb.SendFanoutReply{Success: true}, nil
}

func (s *RabbitMQService) SendDirect(ctx context.Context, req *pb.SendDirectRequest) (*pb.SendDirectReply, error) {
	if err := s.uc.SendToExchange(ctx, req.ExchangeName, "direct", req.RoutingKey, req.Message); err != nil {
		return nil, mapRabbitMQErr(err)
	}
	return &pb.SendDirectReply{Success: true}, nil
}

func (s *RabbitMQService) SendTopic(ctx context.Context, req *pb.SendTopicRequest) (*pb.SendTopicReply, error) {
	if err := s.uc.SendToExchange(ctx, req.ExchangeName, "topic", req.RoutingKey, req.Message); err != nil {
		return nil, mapRabbitMQErr(err)
	}
	return &pb.SendTopicReply{Success: true}, nil
}

func (s *RabbitMQService) SendTask(ctx context.Context, req *pb.SendTaskRequest) (*pb.SendTaskReply, error) {
	payload := map[string]string{"task": req.TaskName, "payload": req.Payload}
	if err := s.uc.SendJSON(ctx, req.QueueName, payload); err != nil {
		return nil, mapRabbitMQErr(err)
	}
	return &pb.SendTaskReply{Success: true}, nil
}

func (s *RabbitMQService) SendBatch(ctx context.Context, req *pb.SendBatchRequest) (*pb.SendBatchReply, error) {
	sent, err := s.uc.SendBatch(ctx, req.QueueName, req.Messages)
	if err != nil {
		return nil, mapRabbitMQErr(err)
	}
	return &pb.SendBatchReply{Success: true, SentCount: int32(sent)}, nil
}

func (s *RabbitMQService) HealthCheck(ctx context.Context, _ *pb.HealthCheckRequest) (*pb.HealthCheckReply, error) {
	if err := s.uc.HealthCheck(ctx); err != nil {
		return &pb.HealthCheckReply{Healthy: false, Message: err.Error()}, nil
	}
	return &pb.HealthCheckReply{Healthy: true, Message: "rabbitmq connected"}, nil
}

func (s *RabbitMQService) GetQueueInfo(ctx context.Context, req *pb.GetQueueInfoRequest) (*pb.GetQueueInfoReply, error) {
	info, err := s.uc.GetQueueInfo(ctx, req.Queue)
	if err != nil {
		return nil, mapRabbitMQErr(err)
	}
	return &pb.GetQueueInfoReply{
		Name:      info.Name,
		Messages:  int32(info.Messages),
		Consumers: int32(info.Consumers),
	}, nil
}

func (s *RabbitMQService) PeekMessages(ctx context.Context, req *pb.PeekMessagesRequest) (*pb.PeekMessagesReply, error) {
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 10
	}
	msgs, err := s.uc.PeekMessages(ctx, req.Queue, limit)
	if err != nil {
		return nil, mapRabbitMQErr(err)
	}
	return &pb.PeekMessagesReply{Messages: toPBMessages(msgs), Count: int32(len(msgs))}, nil
}

func (s *RabbitMQService) ConsumeMessages(ctx context.Context, req *pb.ConsumeMessagesRequest) (*pb.ConsumeMessagesReply, error) {
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 10
	}
	msgs, err := s.uc.ConsumeMessages(ctx, req.Queue, limit)
	if err != nil {
		return nil, mapRabbitMQErr(err)
	}
	return &pb.ConsumeMessagesReply{Messages: toPBMessages(msgs), Count: int32(len(msgs))}, nil
}

func (s *RabbitMQService) PurgeQueue(ctx context.Context, req *pb.PurgeQueueRequest) (*pb.PurgeQueueReply, error) {
	n, err := s.uc.PurgeQueue(ctx, req.Queue)
	if err != nil {
		return nil, mapRabbitMQErr(err)
	}
	return &pb.PurgeQueueReply{PurgedCount: int32(n)}, nil
}

func (s *RabbitMQService) DeleteQueue(ctx context.Context, req *pb.DeleteQueueRequest) (*pb.DeleteQueueReply, error) {
	n, err := s.uc.DeleteQueue(ctx, req.Queue, req.IfUnused, req.IfEmpty)
	if err != nil {
		return nil, mapRabbitMQErr(err)
	}
	return &pb.DeleteQueueReply{DeletedCount: int32(n)}, nil
}

func toPBMessages(msgs []biz.RabbitMQMessage) []*pb.QueueMessageItem {
	out := make([]*pb.QueueMessageItem, len(msgs))
	for i, m := range msgs {
		out[i] = &pb.QueueMessageItem{
			Body:         m.Body,
			ContentType:  m.ContentType,
			RoutingKey:   m.RoutingKey,
			Exchange:     m.Exchange,
			Timestamp:    m.Timestamp.Unix(),
			Redelivered:  m.Redelivered,
			Headers:      m.Headers,
		}
	}
	return out
}

