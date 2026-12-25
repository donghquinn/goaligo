package goalimtalktest_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	goalimtalk "github.com/donghquinn/goaligo"
	"github.com/donghquinn/goaligo/goalimtalktest"
)

func message(content string) *goalimtalk.Message {
	return &goalimtalk.Message{
		TemplateCode: "TP_0001",
		Recipients: []goalimtalk.Recipient{{
			Phone:    "01012345678",
			Content:  content,
			Buttons:  []goalimtalk.Button{{Type: goalimtalk.ButtonAddChannel, Name: "채널 추가"}},
			Fallback: &goalimtalk.Fallback{Content: content},
		}},
	}
}

func TestRecorderSend(t *testing.T) {
	var r goalimtalktest.Recorder
	msg := message("hello")

	got, err := r.Send(context.Background(), msg)
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if want := (goalimtalk.Result{MessageID: "test-1", Accepted: 1}); *got != want {
		t.Errorf("Send() = %+v, want %+v", *got, want)
	}

	// Changing the caller's message must not change what was recorded.
	msg.Recipients[0].Content = "changed"
	msg.Recipients[0].Buttons[0].Name = "changed"
	msg.Recipients[0].Fallback.Content = "changed"

	msgs := r.Messages()
	if len(msgs) != 1 {
		t.Fatalf("Messages() has %d messages, want 1", len(msgs))
	}
	rc := msgs[0].Recipients[0]
	if rc.Content != "hello" || rc.Buttons[0].Name != "채널 추가" || rc.Fallback.Content != "hello" {
		t.Errorf("recorded recipient = %+v, want the original content", rc)
	}
}

func TestRecorderSendInvalid(t *testing.T) {
	var r goalimtalktest.Recorder
	_, err := r.Send(context.Background(), &goalimtalk.Message{})
	if !errors.Is(err, goalimtalk.ErrInvalidMessage) {
		t.Fatalf("Send() error = %v, want ErrInvalidMessage", err)
	}
	if n := len(r.Messages()); n != 0 {
		t.Errorf("Messages() has %d messages, want 0", n)
	}
}

func TestRecorderSendCanceled(t *testing.T) {
	var r goalimtalktest.Recorder
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := r.Send(ctx, message("hi")); !errors.Is(err, context.Canceled) {
		t.Fatalf("Send() error = %v, want context.Canceled", err)
	}
}

func TestRecorderFailWith(t *testing.T) {
	var r goalimtalktest.Recorder
	wantErr := errors.New("provider down")
	r.FailWith(wantErr)

	if _, err := r.Send(context.Background(), message("hi")); !errors.Is(err, wantErr) {
		t.Fatalf("Send() error = %v, want %v", err, wantErr)
	}

	r.Reset()
	if _, err := r.Send(context.Background(), message("hi")); err != nil {
		t.Fatalf("Send() after Reset error = %v", err)
	}
	if n := len(r.Messages()); n != 1 {
		t.Errorf("Messages() has %d messages, want 1", n)
	}
}

// notifyOrder stands in for application code that depends only on Sender.
func notifyOrder(ctx context.Context, s goalimtalk.Sender, phone, name string) error {
	_, err := s.Send(ctx, &goalimtalk.Message{
		TemplateCode: "ORDER_RECEIVED",
		Recipients: []goalimtalk.Recipient{{
			Phone:   phone,
			Content: name + "님, 주문이 접수되었습니다.",
		}},
	})
	return err
}

func ExampleRecorder() {
	var r goalimtalktest.Recorder

	if err := notifyOrder(context.Background(), &r, "01012345678", "홍길동"); err != nil {
		fmt.Println("error:", err)
		return
	}

	for _, m := range r.Messages() {
		fmt.Println(m.TemplateCode, m.Recipients[0].Content)
	}
	// Output: ORDER_RECEIVED 홍길동님, 주문이 접수되었습니다.
}
