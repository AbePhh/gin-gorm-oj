package test

import (
	"crypto/tls"
	"fmt"
	"net/smtp"
	"testing"

	"github.com/AbePhh/gin-gorm-oj/helper"
	"github.com/jordan-wright/email"
)

func TestEmail(t *testing.T) {

	e := email.NewEmail()
	e.From = "GET <zhb2528637269@163.com>"
	e.To = []string{"1017346672@qq.com"}
	e.Subject = "验证码发送测试"

	e.HTML = []byte("<b>一分钟后我的手将会出现在小妮的屁屁附近</b>")
	//err := e.Send("smtp.163.com:587", smtp.PlainAuth("", "zhb2528637269@163.com", "SErSScGPCmawRsNB", "smtp.163.com"))
	err := e.SendWithTLS("smtp.163.com:465",
		smtp.PlainAuth("", "zhb2528637269@163.com", "SErSScGPCmawRsNB", "smtp.163.com"),
		&tls.Config{InsecureSkipVerify: true, ServerName: "smtp.163.com"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRandom(t *testing.T) {
	s := helper.GenerateRandom()
	fmt.Printf("s: %v\n", s)
}
