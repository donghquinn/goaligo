package aligo_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	goalimtalk "github.com/donghquinn/goaligo"
	"github.com/donghquinn/goaligo/aligo"
)

func ExampleNew() {
	client, err := aligo.New(aligo.Config{
		APIKey:      os.Getenv("ALIGO_API_KEY"),
		UserID:      os.Getenv("ALIGO_USER_ID"),
		SenderKey:   os.Getenv("ALIGO_SENDER_KEY"),
		SenderPhone: "0212345678",
	})
	if err != nil {
		log.Fatal(err)
	}

	// The client satisfies the provider-neutral interface.
	var sender goalimtalk.Sender = client
	_ = sender
}

func ExampleClient_Send() {
	client, err := aligo.New(aligo.Config{
		APIKey:      os.Getenv("ALIGO_API_KEY"),
		UserID:      os.Getenv("ALIGO_USER_ID"),
		SenderKey:   os.Getenv("ALIGO_SENDER_KEY"),
		SenderPhone: "0212345678",
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	res, err := client.Send(ctx, &goalimtalk.Message{
		TemplateCode: "TP_0001",
		Recipients: []goalimtalk.Recipient{{
			Phone:   "01012345678",
			Name:    "홍길동",
			Content: "[예시상점] 홍길동님, 주문이 접수되었습니다.",
			Buttons: []goalimtalk.Button{{
				Type:      goalimtalk.ButtonWebLink,
				Name:      "주문 확인",
				MobileURL: "https://m.example.com/orders/1",
			}},
			Fallback: &goalimtalk.Fallback{
				Content: "[예시상점] 주문이 접수되었습니다.",
			},
		}},
	})

	var apiErr *aligo.APIError
	switch {
	case errors.As(err, &apiErr):
		fmt.Printf("aligo rejected the request: code %d: %s\n", apiErr.Code, apiErr.Message)
		return
	case err != nil:
		fmt.Println("send:", err)
		return
	}
	fmt.Println("message id:", res.MessageID)
}
