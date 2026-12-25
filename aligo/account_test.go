package aligo

import (
	"context"
	"reflect"
	"testing"
)

func TestClientRemaining(t *testing.T) {
	f := newFakeAligo(t)
	f.respond("/heartinfo/", 0, `{"code":0,"message":"","list":{"SMS_CNT":100,"LMS_CNT":"40","MMS_CNT":15,"ALT_CNT":"520","FTS_CNT":300,"FTI_CNT":"150.5"}}`)
	c := newTestClient(t, f)

	got, err := c.Remaining(context.Background())
	if err != nil {
		t.Fatalf("Remaining() error = %v", err)
	}
	want := Remaining{SMS: 100, LMS: 40, MMS: 15, AlimTalk: 520, FriendTalkText: 300, FriendTalkImage: 150}
	if *got != want {
		t.Errorf("Remaining() = %+v, want %+v", *got, want)
	}
}

func TestClientTemplates(t *testing.T) {
	f := newFakeAligo(t)
	f.respond("/template/list/", 0, `{
		"code": 0,
		"message": "정상적으로 조회하였습니다.",
		"list": [{
			"templtCode": "TP_0001",
			"templtName": "주문 접수",
			"templtContent": "#{이름}님, 주문이 접수되었습니다.",
			"templateEmType": "NONE",
			"templtTitle": "",
			"templtSubtitle": "",
			"status": "R",
			"inspStatus": "APR",
			"buttons": [{"ordering":"1","name":"주문 보기","linkType":"WL","linkTypeName":"웹링크","linkMo":"https://m.example.com","linkPc":"","linkIos":"","linkAnd":""}]
		}],
		"info": {"REG":0,"REQ":0,"APR":1,"REJ":0}
	}`)
	c := newTestClient(t, f)

	got, err := c.Templates(context.Background(), "TP_0001")
	if err != nil {
		t.Fatalf("Templates() error = %v", err)
	}
	want := []Template{{
		Code:             "TP_0001",
		Name:             "주문 접수",
		Content:          "#{이름}님, 주문이 접수되었습니다.",
		EmphasisType:     "NONE",
		Status:           "R",
		InspectionStatus: "APR",
		Buttons: []TemplateButton{{
			Name:      "주문 보기",
			LinkType:  "WL",
			MobileURL: "https://m.example.com",
		}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Templates() = %+v, want %+v", got, want)
	}

	fields := f.requestsTo("/template/list/")[0].fields
	if fields["senderkey"] != "sender-key" || fields["tpl_code"] != "TP_0001" {
		t.Errorf("template request fields = %v, want senderkey and tpl_code", fields)
	}
}

func TestClientTemplatesNoSenderKey(t *testing.T) {
	c, err := New(Config{APIKey: "k", UserID: "u"})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if _, err := c.Templates(context.Background(), ""); err == nil {
		t.Error("Templates() error = nil, want error without sender key")
	}
}
