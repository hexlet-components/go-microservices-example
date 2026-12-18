package kafka

import (
	"context"
	"fmt"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/kmsg"
	"os"
	"testing"
	"time"
)

func newClient(t *testing.T, opts ...kgo.Opt) *kgo.Client {
	t.Helper()
	broker := os.Getenv("KAFKA_BROKERS")
	if broker == "" {
		t.Fatal("run mise run test to start Kafka")
	}
	c, err := kgo.NewClient(append([]kgo.Opt{kgo.SeedBrokers(broker)}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func newTopic(t *testing.T, ctx context.Context, c *kgo.Client) string {
	t.Helper()
	name := fmt.Sprintf("audit-%d", time.Now().UnixNano())
	req := kmsg.NewPtrCreateTopicsRequest()
	topic := kmsg.NewCreateTopicsRequestTopic()
	topic.Topic = name
	topic.NumPartitions = 1
	topic.ReplicationFactor = 1
	req.Topics = []kmsg.CreateTopicsRequestTopic{topic}
	res, err := req.RequestWith(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Topics) != 1 || res.Topics[0].ErrorCode != 0 {
		t.Fatal(res.Topics)
	}
	return name
}
func read(t *testing.T, ctx context.Context, c *kgo.Client) *kgo.Record {
	t.Helper()
	batch := c.PollRecords(ctx, 1)
	if errs := batch.Errors(); len(errs) != 0 {
		t.Fatal(errs)
	}
	if batch.NumRecords() != 1 {
		t.Fatal("expected one record", ctx.Err())
	}
	return batch.Records()[0]
}
func TestFirstRecord(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	producer := newClient(t)
	defer producer.Close()
	topic := newTopic(t, ctx, producer)
	if err := producer.ProduceSync(ctx, &kgo.Record{Topic: topic, Key: []byte("a1"), Value: []byte("AuditCreated")}).FirstErr(); err != nil {
		t.Fatal(err)
	}
	consumer := newClient(t, kgo.ConsumeTopics(topic), kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()))
	defer consumer.Close()
	got := read(t, ctx, consumer)
	t.Logf("%s: %s", got.Key, got.Value)
	if string(got.Key) != "a1" || string(got.Value) != "AuditCreated" {
		t.Fatal(got)
	}
}
