package goalimtalk

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"
)

// Limits imposed by Kakao on AlimTalk messages.
const (
	// MaxContentLength is the most characters (runes) a message body may hold.
	MaxContentLength = 1000
	// MaxButtons is the most buttons a single message may carry.
	MaxButtons = 5
)

// ErrInvalidMessage is returned, wrapped, when a [Message] fails validation
// before it is sent. Test for it with [errors.Is].
var ErrInvalidMessage = errors.New("goalimtalk: invalid message")

// Sender sends AlimTalk messages through a provider.
//
// Implementations must be safe for concurrent use.
type Sender interface {
	// Send delivers msg to each of its recipients. A nil error means the
	// provider accepted the request; delivery to handsets happens later and
	// may still fail for individual recipients (see Result.Failed).
	Send(ctx context.Context, msg *Message) (*Result, error)
}

// SenderFunc adapts an ordinary function to the [Sender] interface.
type SenderFunc func(ctx context.Context, msg *Message) (*Result, error)

// Send calls f(ctx, msg).
func (f SenderFunc) Send(ctx context.Context, msg *Message) (*Result, error) {
	return f(ctx, msg)
}

// Message is one AlimTalk send request: a single approved template sent to
// one or more recipients.
type Message struct {
	// TemplateCode identifies the Kakao-approved template. Required.
	TemplateCode string

	// Subject is an internal title for the message. Kakao does not show it
	// to the recipient, but some providers require it; when empty, providers
	// may substitute TemplateCode.
	Subject string

	// ScheduledAt reserves the message for later delivery. The zero value
	// sends immediately.
	ScheduledAt time.Time

	// Recipients receive the message. At least one is required; providers
	// may also impose a maximum per request.
	Recipients []Recipient
}

// Recipient is one receiver of a [Message] and the rendered content they get.
type Recipient struct {
	// Phone is the receiver's mobile number, such as "01012345678". Required.
	Phone string

	// Name is the receiver's name, kept by the provider for reporting.
	Name string

	// Content is the template body with its variables filled in. Required,
	// at most MaxContentLength characters.
	Content string

	// EmphasisTitle is the highlighted title of an emphasis-type template.
	EmphasisTitle string

	// Buttons must match the buttons registered with the template.
	Buttons []Button

	// Fallback, when set, is sent as SMS/LMS if AlimTalk delivery fails,
	// for example when the receiver does not use KakaoTalk.
	Fallback *Fallback
}

// Fallback is the SMS/LMS text sent when AlimTalk delivery fails.
type Fallback struct {
	// Subject is the LMS title. Optional for short messages.
	Subject string
	// Content is the text message body. Required.
	Content string
}

// ButtonType is the kind of action an AlimTalk button performs.
type ButtonType string

// Button types defined by Kakao.
const (
	ButtonDeliveryTracking ButtonType = "DS" // 배송조회
	ButtonWebLink          ButtonType = "WL" // 웹링크
	ButtonAppLink          ButtonType = "AL" // 앱링크
	ButtonBotKeyword       ButtonType = "BK" // 봇키워드
	ButtonMessageDelivery  ButtonType = "MD" // 메시지전달
	ButtonConsultation     ButtonType = "BC" // 상담톡전환
	ButtonBotTransfer      ButtonType = "BT" // 봇전환
	ButtonAddChannel       ButtonType = "AC" // 채널 추가
)

// Button is an action button attached to a message.
type Button struct {
	Type ButtonType
	Name string

	// MobileURL and PCURL are used by web-link buttons; MobileURL is required
	// for ButtonWebLink.
	MobileURL string
	PCURL     string

	// IOSScheme and AndroidScheme are app schemes used by app-link buttons.
	IOSScheme     string
	AndroidScheme string
}

// Result reports what the provider accepted.
type Result struct {
	// MessageID is the provider's identifier for the request, used to query
	// history or cancel a reservation.
	MessageID string
	// Accepted is the number of recipients the provider queued.
	Accepted int
	// Failed is the number of recipients the provider rejected.
	Failed int
}

// Validate reports whether m satisfies the rules every provider shares.
// The error wraps [ErrInvalidMessage]. Providers call it before sending and
// may apply stricter rules of their own.
func (m *Message) Validate() error {
	if m == nil {
		return invalid("message is nil")
	}
	if m.TemplateCode == "" {
		return invalid("template code is required")
	}
	if len(m.Recipients) == 0 {
		return invalid("at least one recipient is required")
	}
	for i := range m.Recipients {
		if err := m.Recipients[i].validate(); err != nil {
			return fmt.Errorf("recipient %d: %w", i, err)
		}
	}
	return nil
}

func (r *Recipient) validate() error {
	if r.Phone == "" {
		return invalid("phone is required")
	}
	if r.Content == "" {
		return invalid("content is required")
	}
	if n := utf8.RuneCountInString(r.Content); n > MaxContentLength {
		return invalid(fmt.Sprintf("content has %d characters, the limit is %d", n, MaxContentLength))
	}
	if len(r.Buttons) > MaxButtons {
		return invalid(fmt.Sprintf("%d buttons, the limit is %d", len(r.Buttons), MaxButtons))
	}
	for i, b := range r.Buttons {
		if err := b.validate(); err != nil {
			return fmt.Errorf("button %d: %w", i, err)
		}
	}
	if r.Fallback != nil && r.Fallback.Content == "" {
		return invalid("fallback content is required when fallback is set")
	}
	return nil
}

func (b Button) validate() error {
	if b.Type == "" {
		return invalid("type is required")
	}
	if b.Name == "" {
		return invalid("name is required")
	}
	if b.Type == ButtonWebLink && b.MobileURL == "" {
		return invalid("web link button needs a mobile URL")
	}
	return nil
}

func invalid(reason string) error {
	return fmt.Errorf("%w: %s", ErrInvalidMessage, reason)
}
