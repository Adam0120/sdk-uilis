// Package mail 发送短信
package mail

import (
	"fmt"
	"github.com/Adam0120/sdk-uilis/config"
	"sync"
)

type From struct {
	Address string
	Name    string
}

type Email struct {
	From    From
	To      []string
	Bcc     []string
	Cc      []string
	Subject string
	Text    []byte // Plaintext message (optional)
	HTML    []byte // Html message (optional)
}

type Mailer struct {
	Driver Driver
}

var once sync.Once
var internalMailer *Mailer

// NewMailer 单例模式获取
func NewMailer() *Mailer {
	once.Do(func() {
		internalMailer = &Mailer{
			Driver: &SMTP{},
		}
	})

	return internalMailer
}

func (mailer *Mailer) Send(email Email) bool {
	return mailer.Driver.Send(email, config.GetStringMapString("mail.smtp"))
}

// SendAdminEmail 发送官网用户信息到管理员邮件
func (mailer *Mailer) SendAdminEmail(name, email, msg string) bool {
	adminEmail := config.Get("app.admin_email")
	content := fmt.Sprintf("<h3>姓名: %s</h3><h3>邮箱: %s</h3><h4>留言: %s</h4>", name, email, msg)
	// 发送邮件
	return mailer.Send(Email{
		From: From{
			Address: config.GetString("mail.from.address"),
			Name:    config.GetString("mail.from.name"),
		},
		To:      []string{adminEmail},
		Subject: "官网留言邮件",
		HTML:    []byte(content),
	})
}

// SendWarningEmail 发送警告邮件验证码
func (mailer *Mailer) SendWarningEmail(info string) error {
	email := config.Get("app.admin_email")
	content := fmt.Sprintf("<h4>%s</h4>", info)
	// 发送邮件
	mailer.Send(Email{
		From: From{
			Address: config.GetString("mail.from.address"),
			Name:    config.GetString("mail.from.name"),
		},
		To:      []string{email},
		Subject: "告警邮件",
		HTML:    []byte(content),
	})
	return nil
}
