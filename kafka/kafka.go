package kafka

import (
	"context"
	"github.com/Adam0120/sdk-uilis/gopool"
	"github.com/Adam0120/sdk-uilis/helpers"
	"github.com/Adam0120/sdk-uilis/logger"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
	"time"
)

func KafkaSentMsg(topic, key string, param interface{}) {
	msg := kafka.Message{
		Key:   []byte(key),
		Value: []byte(helpers.ToJson(param)),
		Topic: topic,
		Time:  time.Now().Local(),
	}
	err := KGOWriter.WriteMessages(context.Background(), msg)

	if err != nil {
		gopool.Pool.Submit(func() {
			logger.Error("kafka发送失败:", zap.Error(err),
				zap.String("topic", topic),
				zap.String("key", key),
				zap.String("param", helpers.ToJson(param)))
		})
	}
	return
}
