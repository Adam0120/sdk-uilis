package kafka

import (
	"github.com/Adam0120/sdk-utils/config"
	"github.com/segmentio/kafka-go"
	"time"
)

var KGOWriter *kafka.Writer

// InitKafka 初始化连接池
func InitKafka() {
	KGOWriter = &kafka.Writer{
		Addr:            kafka.TCP(config.GetStringSlice("kafka.kafka_host")...),
		Balancer:        kafka.CRC32Balancer{},
		RequiredAcks:    kafka.RequireOne,
		BatchSize:       1000,
		WriteBackoffMin: 100 * time.Millisecond,
	}
}
