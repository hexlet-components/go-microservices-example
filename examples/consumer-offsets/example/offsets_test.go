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
func TestResume(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 35*time.Second)
	defer cancel()
	producer := newClient(t)
	defer producer.Close()
	topic := newTopic(t, ctx, producer)
	for _, id := range []string{"a1", "a2"} {
		if err := producer.ProduceSync(ctx, &kgo.Record{Topic: topic, Value: []byte(id)}).FirstErr(); err != nil {
			t.Fatal(err)
		}
	}
	join := func() *kgo.Client {
		return newClient(t, kgo.ConsumeTopics(topic), kgo.ConsumerGroup(topic+"-reports"), kgo.DisableAutoCommit(), kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()))
	}
	first := join()
	func() {
		defer first.Close()
		done := read(t, ctx, first)
		if string(done.Value) != "a1" {
			t.Fatal(done)
		}
		if err := first.CommitRecords(ctx, done); err != nil {
			t.Fatal(err)
		}
		pending := read(t, ctx, first)
		if string(pending.Value) != "a2" {
			t.Fatal(pending)
		}
		t.Logf("stopping before commit at offset %d", pending.Offset)
	}()
	second := join()
	defer second.Close()
	replay := read(t, ctx, second)
	if replay.Offset != 1 || string(replay.Value) != "a2" {
		t.Fatal(replay)
	}
	t.Logf("resumed at offset %d: %s", replay.Offset, replay.Value)
}
