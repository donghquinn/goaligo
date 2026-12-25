package goalimtalk_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	goalimtalk "github.com/donghquinn/goaligo"
)

func validMessage() *goalimtalk.Message {
	return &goalimtalk.Message{
		TemplateCode: "TP_0001",
		Recipients: []goalimtalk.Recipient{{
			Phone:   "01012345678",
			Content: "hello",
		}},
	}
}

func TestMessageValidate(t *testing.T) {
	tests := []struct {
		name    string
		give    func(m *goalimtalk.Message)
		wantErr bool
	}{
		{name: "valid", give: func(*goalimtalk.Message) {}},
		{name: "missing template", give: func(m *goalimtalk.Message) { m.TemplateCode = "" }, wantErr: true},
		{name: "no recipients", give: func(m *goalimtalk.Message) { m.Recipients = nil }, wantErr: true},
		{name: "missing phone", give: func(m *goalimtalk.Message) { m.Recipients[0].Phone = "" }, wantErr: true},
		{name: "missing content", give: func(m *goalimtalk.Message) { m.Recipients[0].Content = "" }, wantErr: true},
		{
			name: "content at limit counts runes",
			give: func(m *goalimtalk.Message) {
				m.Recipients[0].Content = strings.Repeat("가", goalimtalk.MaxContentLength)
			},
		},
		{
			name: "content too long",
			give: func(m *goalimtalk.Message) {
				m.Recipients[0].Content = strings.Repeat("a", goalimtalk.MaxContentLength+1)
			},
			wantErr: true,
		},
		{
			name: "too many buttons",
			give: func(m *goalimtalk.Message) {
				b := goalimtalk.Button{Type: goalimtalk.ButtonAddChannel, Name: "채널 추가"}
				m.Recipients[0].Buttons = []goalimtalk.Button{b, b, b, b, b, b}
			},
			wantErr: true,
		},
		{
			name: "web link without mobile url",
			give: func(m *goalimtalk.Message) {
				m.Recipients[0].Buttons = []goalimtalk.Button{{Type: goalimtalk.ButtonWebLink, Name: "go"}}
			},
			wantErr: true,
		},
		{
			name:    "fallback without content",
			give:    func(m *goalimtalk.Message) { m.Recipients[0].Fallback = &goalimtalk.Fallback{Subject: "s"} },
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := validMessage()
			tt.give(m)
			err := m.Validate()
			if tt.wantErr {
				if !errors.Is(err, goalimtalk.ErrInvalidMessage) {
					t.Fatalf("Validate() = %v, want ErrInvalidMessage", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Validate() = %v, want nil", err)
			}
		})
	}
}

func TestNilMessageValidate(t *testing.T) {
	var m *goalimtalk.Message
	if err := m.Validate(); !errors.Is(err, goalimtalk.ErrInvalidMessage) {
		t.Fatalf("Validate() = %v, want ErrInvalidMessage", err)
	}
}

func TestSenderFunc(t *testing.T) {
	var s goalimtalk.Sender = goalimtalk.SenderFunc(func(context.Context, *goalimtalk.Message) (*goalimtalk.Result, error) {
		return &goalimtalk.Result{MessageID: "x"}, nil
	})
	got, err := s.Send(context.Background(), validMessage())
	if err != nil || got.MessageID != "x" {
		t.Fatalf("Send() = %v, %v", got, err)
	}
}
