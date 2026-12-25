package goalimtalk_test

import (
	"context"
	"fmt"
	"time"

	goalimtalk "github.com/donghquinn/goaligo"
)

// OrderNotifier is application code that depends only on the interface, so
// the provider is chosen by whoever constructs it.
type OrderNotifier struct {
	sender goalimtalk.Sender
}

func (n *OrderNotifier) Notify(ctx context.Context, phone, name string) error {
	_, err := n.sender.Send(ctx, &goalimtalk.Message{
		TemplateCode: "ORDER_RECEIVED",
		Recipients: []goalimtalk.Recipient{{
			Phone:   phone,
			Name:    name,
			Content: name + "님, 주문이 접수되었습니다.",
		}},
	})
	if err != nil {
		return fmt.Errorf("notify order: %w", err)
	}
	return nil
}

func ExampleSender() {
	// In production: client, err := aligo.New(...); sender = client.
	// Here a SenderFunc prints instead of sending.
	sender := goalimtalk.SenderFunc(func(_ context.Context, m *goalimtalk.Message) (*goalimtalk.Result, error) {
		fmt.Println(m.TemplateCode, "->", m.Recipients[0].Phone)
		return &goalimtalk.Result{Accepted: len(m.Recipients)}, nil
	})

	n := &OrderNotifier{sender: sender}
	if err := n.Notify(context.Background(), "01012345678", "홍길동"); err != nil {
		fmt.Println(err)
	}
	// Output: ORDER_RECEIVED -> 01012345678
}

func ExampleMessage_Validate() {
	msg := &goalimtalk.Message{
		TemplateCode: "TP_0001",
		ScheduledAt:  time.Now().Add(time.Hour),
	}
	fmt.Println(msg.Validate())
	// Output: goalimtalk: invalid message: at least one recipient is required
}
