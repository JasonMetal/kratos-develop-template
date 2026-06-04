package biz

import (
	"context"
	"errors"
	"testing"
)

type mockRabbitMQRepo struct {
	sendMessageErr error
	sentQueue      string
	sentMessage    string
	sentExchange   string
	batchCount     int
	healthErr      error
	queueInfo      *QueueInfo
	peekMsgs       []RabbitMQMessage
	purgeCount     int
}

func (m *mockRabbitMQRepo) SendMessage(_ context.Context, queueName, message string) error {
	m.sentQueue = queueName
	m.sentMessage = message
	return m.sendMessageErr
}

func (m *mockRabbitMQRepo) SendToExchange(_ context.Context, exchange, _, _, message string) error {
	m.sentExchange = exchange
	m.sentMessage = message
	return nil
}

func (m *mockRabbitMQRepo) SendJSON(_ context.Context, queueName string, _ interface{}) error {
	m.sentQueue = queueName
	return nil
}

func (m *mockRabbitMQRepo) SendBatch(_ context.Context, queueName string, messages []string) (int, error) {
	m.sentQueue = queueName
	m.batchCount = len(messages)
	return len(messages), nil
}

func (m *mockRabbitMQRepo) HealthCheck(_ context.Context) error {
	return m.healthErr
}

func (m *mockRabbitMQRepo) DeclareAndGetQueueInfo(_ context.Context, queueName string) (*QueueInfo, error) {
	if m.queueInfo != nil {
		return m.queueInfo, nil
	}
	return &QueueInfo{Name: queueName, Messages: 2, Consumers: 1}, nil
}

func (m *mockRabbitMQRepo) PeekMessages(_ context.Context, _ string, _ int) ([]RabbitMQMessage, error) {
	return m.peekMsgs, nil
}

func (m *mockRabbitMQRepo) ConsumeMessages(_ context.Context, _ string, limit int) ([]RabbitMQMessage, error) {
	if len(m.peekMsgs) > limit {
		return m.peekMsgs[:limit], nil
	}
	return m.peekMsgs, nil
}

func (m *mockRabbitMQRepo) PurgeQueue(_ context.Context, _ string) (int, error) {
	return m.purgeCount, nil
}

func (m *mockRabbitMQRepo) DeleteQueue(_ context.Context, _ string, _, _ bool) (int, error) {
	return 1, nil
}

func TestRabbitMQUseCase_SendMessage(t *testing.T) {
	repo := &mockRabbitMQRepo{}
	uc := NewRabbitMQUseCase(repo)
	if err := uc.SendMessage(context.Background(), "q1", "hello"); err != nil {
		t.Fatal(err)
	}
	if repo.sentQueue != "q1" || repo.sentMessage != "hello" {
		t.Fatalf("unexpected send: queue=%q msg=%q", repo.sentQueue, repo.sentMessage)
	}
}

func TestRabbitMQUseCase_SendMessage_Error(t *testing.T) {
	want := errors.New("publish failed")
	repo := &mockRabbitMQRepo{sendMessageErr: want}
	uc := NewRabbitMQUseCase(repo)
	if err := uc.SendMessage(context.Background(), "q", "m"); !errors.Is(err, want) {
		t.Fatalf("expected %v, got %v", want, err)
	}
}

func TestRabbitMQUseCase_SendToExchange(t *testing.T) {
	repo := &mockRabbitMQRepo{}
	uc := NewRabbitMQUseCase(repo)
	if err := uc.SendToExchange(context.Background(), "ex1", "direct", "rk", "body"); err != nil {
		t.Fatal(err)
	}
	if repo.sentExchange != "ex1" || repo.sentMessage != "body" {
		t.Fatalf("unexpected exchange send: ex=%q msg=%q", repo.sentExchange, repo.sentMessage)
	}
}

func TestRabbitMQUseCase_SendBatch(t *testing.T) {
	repo := &mockRabbitMQRepo{}
	uc := NewRabbitMQUseCase(repo)
	n, err := uc.SendBatch(context.Background(), "batch-q", []string{"a", "b", "c"})
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 || repo.batchCount != 3 {
		t.Fatalf("expected 3 sent, got n=%d batch=%d", n, repo.batchCount)
	}
}

func TestRabbitMQUseCase_HealthCheck(t *testing.T) {
	uc := NewRabbitMQUseCase(&mockRabbitMQRepo{})
	if err := uc.HealthCheck(context.Background()); err != nil {
		t.Fatal(err)
	}
	uc = NewRabbitMQUseCase(&mockRabbitMQRepo{healthErr: errors.New("down")})
	if err := uc.HealthCheck(context.Background()); err == nil {
		t.Fatal("expected health error")
	}
}

func TestRabbitMQUseCase_GetQueueInfo(t *testing.T) {
	repo := &mockRabbitMQRepo{
		queueInfo: &QueueInfo{Name: "my-q", Messages: 5, Consumers: 2},
	}
	uc := NewRabbitMQUseCase(repo)
	info, err := uc.GetQueueInfo(context.Background(), "my-q")
	if err != nil {
		t.Fatal(err)
	}
	if info.Messages != 5 || info.Consumers != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

func TestRabbitMQUseCase_PeekAndConsume(t *testing.T) {
	msgs := []RabbitMQMessage{{Body: "one"}, {Body: "two"}}
	uc := NewRabbitMQUseCase(&mockRabbitMQRepo{peekMsgs: msgs})

	peeked, err := uc.PeekMessages(context.Background(), "q", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(peeked) != 2 {
		t.Fatalf("peek len=%d", len(peeked))
	}

	consumed, err := uc.ConsumeMessages(context.Background(), "q", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(consumed) != 1 {
		t.Fatalf("consume len=%d", len(consumed))
	}
}

func TestRabbitMQUseCase_PurgeAndDelete(t *testing.T) {
	uc := NewRabbitMQUseCase(&mockRabbitMQRepo{purgeCount: 7})
	n, err := uc.PurgeQueue(context.Background(), "q")
	if err != nil || n != 7 {
		t.Fatalf("purge: n=%d err=%v", n, err)
	}
	n, err = uc.DeleteQueue(context.Background(), "q", true, true)
	if err != nil || n != 1 {
		t.Fatalf("delete: n=%d err=%v", n, err)
	}
}
