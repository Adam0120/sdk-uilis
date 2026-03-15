package rabbitmq

import (
	"context"
	"github.com/Adam0120/sdk-uilis/config"
	amqp "github.com/rabbitmq/amqp091-go"
	"log"
)

type mq struct {
	Conn    *amqp.Connection
	Channel *amqp.Channel
	Ctx     context.Context
}

type CreateOrder struct {
	PlayerId string `json:"playerId"`
	GoodsId  string `json:"goodsId"`
	Rate     string `json:"rate"`
	Time     string `json:"time"`
	Sign     string `json:"sign"`
	ServerId string `json:"server_id"`
}

type MsgStruct struct {
	RetryCount int          `json:"retryCount"`
	Data       string       `json:"data"`
	AppId      string       `json:"appId"`
	Url        string       `json:"url"`
	Bsn        string       `json:"bsn"`
	Tsn        string       `json:"tsn"`
	Param      *CreateOrder `json:"param"`
}

var delayList = []string{
	"10",
	"15000",
	"180000",
	"600000",
	"1800000",
	"1800000",
	"3600000",
	"7200000",
	"21600000",
	"54000000",
} // 延迟队列

var RBMQ mq

func InitRabbitMQ() {
	amqpURL := config.Get("rabbitmq.amqp")
	if amqpURL == "" {
		panic("rabbitmq amqp URL is not configured")
	}
	queue := config.Get("rabbitmq.queue")
	exchange := config.Get("rabbitmq.exchange")
	routingKey := config.Get("rabbitmq.routing_key")
	vhost := config.Get("rabbitmq.vhost")

	var err error
	conf := amqp.Config{
		Vhost:      vhost,
		Properties: amqp.NewConnectionProperties(),
	}
	RBMQ.Conn, err = amqp.DialConfig(amqpURL, conf)
	if err != nil {
		panic("InitRabbitMQ: " + err.Error())
	}
	RBMQ.Ctx = context.Background()
	RBMQ.Channel, err = RBMQ.Conn.Channel()
	if err != nil {
		log.Fatal("getChannel:", err)
	}
	//建立队列
	_, err = RBMQ.Channel.QueueDeclare(
		queue, //队列名称
		true,  //是否持久化
		false, //是否自动删除
		false, //是否具有排他性
		false, //是否阻塞处理
		nil,
	)
	if err != nil {
		panic("pushMessage:" + err.Error())
	}

	err = RBMQ.Channel.ExchangeDeclare(
		exchange,
		"x-delayed-message",
		true,
		false,
		false,
		false,
		amqp.Table{"x-delayed-type": "direct"})
	if err != nil {
		panic("ExchangeDeclare:" + err.Error())
	}
	// 队列绑定（将队列、routing-key、交换机三者绑定到一起）
	err = RBMQ.Channel.QueueBind(
		queue,
		routingKey,
		exchange,
		false,
		nil)
	if err != nil {
		panic("QueueBind:" + err.Error())
	}
}
