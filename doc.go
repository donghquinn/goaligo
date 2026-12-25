// Package goalimtalk defines a provider-neutral API for sending
// Kakao AlimTalk (카카오 알림톡) messages.
//
// AlimTalk messages cannot be sent to Kakao directly; they go through an
// official dealer such as Aligo. This package holds the types every
// provider shares — [Message], [Recipient], [Button], [Result] — and the
// [Sender] interface that each provider implements. Callers pick a provider
// by importing its subpackage and constructing its client:
//
//	import (
//		goalimtalk "github.com/donghquinn/goaligo"
//		"github.com/donghquinn/goaligo/aligo"
//	)
//
//	client, err := aligo.New(aligo.Config{
//		APIKey:      os.Getenv("ALIGO_API_KEY"),
//		UserID:      os.Getenv("ALIGO_USER_ID"),
//		SenderKey:   os.Getenv("ALIGO_SENDER_KEY"),
//		SenderPhone: "0212345678",
//	})
//	if err != nil {
//		return err
//	}
//
//	var sender goalimtalk.Sender = client
//	res, err := sender.Send(ctx, &goalimtalk.Message{
//		TemplateCode: "TP_0001",
//		Recipients: []goalimtalk.Recipient{{
//			Phone:   "01012345678",
//			Content: "[Shop] 홍길동님, 주문이 접수되었습니다.",
//		}},
//	})
//
// Code that depends only on [Sender] can switch providers without other
// changes, and can be tested with the in-memory recorder in the
// goalimtalktest subpackage.
//
// The Content of each recipient must match the template approved by Kakao,
// with its variables filled in. Providers reject messages that differ.
package goalimtalk
