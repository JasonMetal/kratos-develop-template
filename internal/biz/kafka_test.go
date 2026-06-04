package biz

import (
	"context"
	"errors"
	"testing"
)

type mockKafkaRepo struct {
	messages       []*KafkaMessage
	partitions     []int32
	oldest, newest int64
	sendMessageErr error
	lastTopic      string
	lastMessage    string
	lastJSONTopic  string
}

func (m *mockKafkaRepo) SendMessage(_ context.Context, topic, message string) error {
	m.lastTopic = topic
	m.lastMessage = message
	return m.sendMessageErr
}

func (m *mockKafkaRepo) SendJSON(_ context.Context, topic string, _ interface{}) error {
	m.lastJSONTopic = topic
	return m.sendMessageErr
}

func (m *mockKafkaRepo) FetchMessages(_ context.Context, topic string, partition int32, offset int64, limit int) ([]*KafkaMessage, error) {
	if len(m.messages) > limit {
		return m.messages[:limit], nil
	}
	return m.messages, nil
}

func (m *mockKafkaRepo) GetTopicPartitions(_ context.Context, _ string) ([]int32, error) {
	if len(m.partitions) == 0 {
		return []int32{0}, nil
	}
	return m.partitions, nil
}

func (m *mockKafkaRepo) GetPartitionOffset(_ context.Context, _ string, _ int32) (int64, int64, error) {
	return m.oldest, m.newest, nil
}

func TestKafkaUseCase_SendMessage(t *testing.T) {
	repo := &mockKafkaRepo{}
	uc := NewKafkaUseCase(repo)
	if err := uc.SendMessage(context.Background(), "topic-a", "payload"); err != nil {
		t.Fatal(err)
	}
	if repo.lastTopic != "topic-a" || repo.lastMessage != "payload" {
		t.Fatalf("send not recorded: topic=%q msg=%q", repo.lastTopic, repo.lastMessage)
	}
}

func TestKafkaUseCase_SendMessage_Error(t *testing.T) {
	want := errors.New("kafka down")
	uc := NewKafkaUseCase(&mockKafkaRepo{sendMessageErr: want})
	if err := uc.SendMessage(context.Background(), "t", "m"); !errors.Is(err, want) {
		t.Fatalf("expected %v, got %v", want, err)
	}
}

func TestKafkaUseCase_SendJSON(t *testing.T) {
	repo := &mockKafkaRepo{}
	uc := NewKafkaUseCase(repo)
	if err := uc.SendJSON(context.Background(), "topic-json", map[string]string{"k": "v"}); err != nil {
		t.Fatal(err)
	}
	if repo.lastJSONTopic != "topic-json" {
		t.Fatalf("expected topic-json, got %q", repo.lastJSONTopic)
	}
}

func TestKafkaUseCase_FetchMessagesPagination(t *testing.T) {
	uc := NewKafkaUseCase(&mockKafkaRepo{
		messages: []*KafkaMessage{{Topic: "t", Partition: 0, Offset: 1}},
		oldest:   0,
		newest:   10,
	})
	result, err := uc.FetchMessages(context.Background(), "t", 0, 0, 10, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(result.Messages))
	}
	if result.Pagination.Page != 1 || result.Pagination.Total != 10 {
		t.Fatalf("pagination: %+v", result.Pagination)
	}
}

func TestKafkaUseCase_FetchMessages_DefaultLimit(t *testing.T) {
	uc := NewKafkaUseCase(&mockKafkaRepo{oldest: 0, newest: 5})
	_, err := uc.FetchMessages(context.Background(), "t", 0, 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestKafkaUseCase_FetchMessages_PageOffset(t *testing.T) {
	repo := &mockKafkaRepo{
		messages: []*KafkaMessage{{Offset: 3}},
		oldest:   0,
		newest:   100,
	}
	uc := NewKafkaUseCase(repo)
	_, err := uc.FetchMessages(context.Background(), "t", 0, 0, 5, 2)
	if err != nil {
		t.Fatal(err)
	}
}

func TestKafkaUseCase_GetTopicInfo(t *testing.T) {
	uc := NewKafkaUseCase(&mockKafkaRepo{
		partitions: []int32{0, 1},
		oldest:     0,
		newest:     20,
	})
	info, err := uc.GetTopicInfo(context.Background(), "my-topic")
	if err != nil {
		t.Fatal(err)
	}
	if info.Topic != "my-topic" || len(info.Partitions) != 2 {
		t.Fatalf("unexpected topic info: %+v", info)
	}
	for _, p := range info.Partitions {
		if p.MessageCount != 20 {
			t.Fatalf("partition %d count=%d", p.Partition, p.MessageCount)
		}
	}
}
