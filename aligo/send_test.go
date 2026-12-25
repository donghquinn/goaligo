package aligo

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	goalimtalk "github.com/donghquinn/goaligo"
)

const _sendOK = `{"code":0,"message":"성공적으로 전송요청 하였습니다.","info":{"type":"AT","mid":421403920,"current":"6.4","unit":6.5,"total":13,"scnt":2,"fcnt":0}}`

func TestClientSend(t *testing.T) {
	f := newFakeAligo(t)
	f.respond("/alimtalk/send/", 0, _sendOK)
	c := newTestClient(t, f, WithTestMode(true))

	msg := &goalimtalk.Message{
		TemplateCode: "TP_0001",
		Subject:      "주문 접수",
		ScheduledAt:  time.Date(2026, 3, 1, 0, 30, 0, 0, time.UTC),
		Recipients: []goalimtalk.Recipient{
			{
				Phone:         "01011112222",
				Name:          "홍길동",
				Content:       "홍길동님, 주문이 접수되었습니다.",
				EmphasisTitle: "주문 접수",
				Buttons: []goalimtalk.Button{{
					Type:      goalimtalk.ButtonWebLink,
					Name:      "주문 보기",
					MobileURL: "https://m.example.com/o/1",
					PCURL:     "https://example.com/o/1",
				}},
				Fallback: &goalimtalk.Fallback{Content: "주문이 접수되었습니다."},
			},
			{
				Phone:    "01033334444",
				Content:  "김철수님, 주문이 접수되었습니다.",
				Fallback: &goalimtalk.Fallback{Subject: "알림", Content: "주문 접수"},
			},
		},
	}

	got, err := c.Send(context.Background(), msg)
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	want := goalimtalk.Result{MessageID: "421403920", Accepted: 2, Failed: 0}
	if *got != want {
		t.Errorf("Send() = %+v, want %+v", *got, want)
	}

	reqs := f.requestsTo("/alimtalk/send/")
	if len(reqs) != 1 {
		t.Fatalf("got %d send requests, want 1", len(reqs))
	}
	fields := reqs[0].fields
	wantFields := map[string]string{
		"apikey":     "key",
		"userid":     "user",
		"token":      "tok-1",
		"senderkey":  "sender-key",
		"tpl_code":   "TP_0001",
		"sender":     "0212345678",
		"senddate":   "20260301093000", // 00:30 UTC is 09:30 KST
		"testMode":   "Y",
		"failover":   "Y",
		"receiver_1": "01011112222",
		"recvname_1": "홍길동",
		"subject_1":  "주문 접수",
		"message_1":  "홍길동님, 주문이 접수되었습니다.",
		"emtitle_1":  "주문 접수",
		"fsubject_1": "주문 접수", // defaults to the message subject
		"fmessage_1": "주문이 접수되었습니다.",
		"receiver_2": "01033334444",
		"subject_2":  "주문 접수",
		"message_2":  "김철수님, 주문이 접수되었습니다.",
		"fsubject_2": "알림",
		"fmessage_2": "주문 접수",
	}
	for k, v := range wantFields {
		if fields[k] != v {
			t.Errorf("field %s = %q, want %q", k, fields[k], v)
		}
	}
	for _, k := range []string{"recvname_2", "emtitle_2", "button_2"} {
		if v, ok := fields[k]; ok {
			t.Errorf("field %s = %q, want it absent", k, v)
		}
	}

	var gotButtons struct {
		Button []button `json:"button"`
	}
	if err := json.Unmarshal([]byte(fields["button_1"]), &gotButtons); err != nil {
		t.Fatalf("decode button_1 %q: %v", fields["button_1"], err)
	}
	wantButton := button{
		Name:         "주문 보기",
		LinkType:     "WL",
		LinkTypeName: "웹링크",
		LinkMo:       "https://m.example.com/o/1",
		LinkPc:       "https://example.com/o/1",
	}
	if len(gotButtons.Button) != 1 || gotButtons.Button[0] != wantButton {
		t.Errorf("button_1 = %+v, want [%+v]", gotButtons.Button, wantButton)
	}
}

func TestClientSendDefaults(t *testing.T) {
	f := newFakeAligo(t)
	f.respond("/alimtalk/send/", 0, _sendOK)
	c := newTestClient(t, f)

	_, err := c.Send(context.Background(), &goalimtalk.Message{
		TemplateCode: "TP_0001",
		Recipients:   []goalimtalk.Recipient{{Phone: "01011112222", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	fields := f.requestsTo("/alimtalk/send/")[0].fields
	if got := fields["subject_1"]; got != "TP_0001" {
		t.Errorf("subject_1 = %q, want template code", got)
	}
	for _, k := range []string{"senddate", "testMode", "failover", "fsubject_1", "fmessage_1"} {
		if v, ok := fields[k]; ok {
			t.Errorf("field %s = %q, want it absent", k, v)
		}
	}
}

func TestClientSendInvalid(t *testing.T) {
	many := make([]goalimtalk.Recipient, MaxRecipients+1)
	for i := range many {
		many[i] = goalimtalk.Recipient{Phone: "01011112222", Content: "hi"}
	}

	tests := []struct {
		name       string
		giveConfig Config
		giveMsg    *goalimtalk.Message
		wantErr    error
	}{
		{
			name:       "common validation",
			giveConfig: testConfig(),
			giveMsg:    &goalimtalk.Message{TemplateCode: "TP"},
			wantErr:    goalimtalk.ErrInvalidMessage,
		},
		{
			name:       "too many recipients",
			giveConfig: testConfig(),
			giveMsg:    &goalimtalk.Message{TemplateCode: "TP", Recipients: many},
			wantErr:    goalimtalk.ErrInvalidMessage,
		},
		{
			name:       "partial fallback",
			giveConfig: testConfig(),
			giveMsg: &goalimtalk.Message{TemplateCode: "TP", Recipients: []goalimtalk.Recipient{
				{Phone: "010", Content: "a", Fallback: &goalimtalk.Fallback{Content: "a"}},
				{Phone: "010", Content: "b"},
			}},
			wantErr: goalimtalk.ErrInvalidMessage,
		},
		{
			name:       "missing sender key",
			giveConfig: Config{APIKey: "k", UserID: "u", SenderPhone: "02"},
			giveMsg: &goalimtalk.Message{TemplateCode: "TP", Recipients: []goalimtalk.Recipient{
				{Phone: "010", Content: "a"},
			}},
		},
		{
			name:       "missing sender phone",
			giveConfig: Config{APIKey: "k", UserID: "u", SenderKey: "s"},
			giveMsg: &goalimtalk.Message{TemplateCode: "TP", Recipients: []goalimtalk.Recipient{
				{Phone: "010", Content: "a"},
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeAligo(t)
			c, err := New(tt.giveConfig, WithBaseURL(f.srv.URL))
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}

			_, err = c.Send(context.Background(), tt.giveMsg)

			if err == nil {
				t.Fatal("Send() error = nil, want error")
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf("Send() error = %v, want %v", err, tt.wantErr)
			}
			if n := len(f.requestsTo("/")); n != 0 {
				t.Errorf("made %d requests, want none for an invalid message", n)
			}
		})
	}
}

func TestClientCancelReservation(t *testing.T) {
	f := newFakeAligo(t)
	f.respond("/cancel/", 0, `{"code":0,"message":"취소완료"}`)
	c := newTestClient(t, f)

	if err := c.CancelReservation(context.Background(), "421403920"); err != nil {
		t.Fatalf("CancelReservation() error = %v", err)
	}
	reqs := f.requestsTo("/cancel/")
	if len(reqs) != 1 || reqs[0].fields["mid"] != "421403920" {
		t.Fatalf("cancel requests = %+v, want one with mid", reqs)
	}

	if err := c.CancelReservation(context.Background(), ""); err == nil {
		t.Error("CancelReservation(\"\") error = nil, want error")
	}
}
