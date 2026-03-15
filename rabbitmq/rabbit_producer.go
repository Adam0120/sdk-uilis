package rabbitmq

import (
	"github.com/Adam0120/sdk-utils/config"
	"github.com/Adam0120/sdk-utils/helpers"
	"github.com/Adam0120/sdk-utils/logger"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

// PushMessage 发送消息
func PushMessage(m *MsgStruct) {
	err := RBMQ.Channel.PublishWithContext(RBMQ.Ctx,
		config.Get("rabbitmq.exchange"),    // exchange
		config.Get("rabbitmq.routing_key"), // routing key
		false,                              // mandatory
		false,                              // immediate
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        helpers.ToJsonByte(m),
			Headers: map[string]interface{}{
				"x-delay": delayList[m.RetryCount],
			},
		})
	if err != nil {
		logger.Error("pushMessageErr",
			zap.Error(err),
			zap.Any("msg", m),
			zap.String("sud", "发送消息失败"))
	}
}
