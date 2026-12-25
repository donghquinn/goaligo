package aligo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	goalimtalk "github.com/donghquinn/goaligo"
)

// MaxRecipients is the most recipients Aligo accepts in one send request.
const MaxRecipients = 500

// _kst is Korea Standard Time, the zone Aligo reads reservation times in.
// Korea has no daylight saving time, so a fixed zone is exact.
var _kst = time.FixedZone("KST", 9*60*60)

var _ goalimtalk.Sender = (*Client)(nil)

// Send sends msg as one Aligo AlimTalk request. It implements
// [goalimtalk.Sender].
//
// A message with more than [MaxRecipients] recipients is rejected; split it
// into several calls. When any recipient has a Fallback, SMS fallback is
// turned on for the request and every recipient must have one.
//
// Result.MessageID is Aligo's mid, used by [Client.CancelReservation].
func (c *Client) Send(ctx context.Context, msg *goalimtalk.Message) (*goalimtalk.Result, error) {
	if err := c.validate(msg); err != nil {
		return nil, err
	}
	form, err := c.sendForm(msg)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Info struct {
			MID          flexString `json:"mid"`
			SuccessCount flexInt    `json:"scnt"`
			FailCount    flexInt    `json:"fcnt"`
		} `json:"info"`
	}
	if err := c.call(ctx, "/alimtalk/send/", form, true, &resp); err != nil {
		return nil, err
	}
	return &goalimtalk.Result{
		MessageID: string(resp.Info.MID),
		Accepted:  int(resp.Info.SuccessCount),
		Failed:    int(resp.Info.FailCount),
	}, nil
}

func (c *Client) validate(msg *goalimtalk.Message) error {
	if err := msg.Validate(); err != nil {
		return fmt.Errorf("aligo: %w", err)
	}
	if c.cfg.SenderKey == "" {
		return errors.New("aligo: config: sender key is required to send")
	}
	if c.cfg.SenderPhone == "" {
		return errors.New("aligo: config: sender phone is required to send")
	}
	if n := len(msg.Recipients); n > MaxRecipients {
		return fmt.Errorf("aligo: %w: %d recipients, the limit per request is %d",
			goalimtalk.ErrInvalidMessage, n, MaxRecipients)
	}
	if hasFallback(msg) {
		for i, r := range msg.Recipients {
			if r.Fallback == nil {
				return fmt.Errorf("aligo: recipient %d: %w: every recipient needs a fallback when any has one",
					i, goalimtalk.ErrInvalidMessage)
			}
		}
	}
	return nil
}

func hasFallback(msg *goalimtalk.Message) bool {
	for _, r := range msg.Recipients {
		if r.Fallback != nil {
			return true
		}
	}
	return false
}

func (c *Client) sendForm(msg *goalimtalk.Message) (map[string]string, error) {
	// About seven fields per recipient plus the shared ones.
	form := make(map[string]string, 7*len(msg.Recipients)+6)
	form["senderkey"] = c.cfg.SenderKey
	form["tpl_code"] = msg.TemplateCode
	form["sender"] = c.cfg.SenderPhone
	if !msg.ScheduledAt.IsZero() {
		form["senddate"] = msg.ScheduledAt.In(_kst).Format("20060102150405")
	}
	if c.opts.isTestMode {
		form["testMode"] = "Y"
	}
	isFailover := hasFallback(msg)
	if isFailover {
		form["failover"] = "Y"
	}

	subject := msg.Subject
	if subject == "" {
		subject = msg.TemplateCode
	}
	for i, r := range msg.Recipients {
		n := "_" + strconv.Itoa(i+1)
		form["receiver"+n] = r.Phone
		form["subject"+n] = subject
		form["message"+n] = r.Content
		if r.Name != "" {
			form["recvname"+n] = r.Name
		}
		if r.EmphasisTitle != "" {
			form["emtitle"+n] = r.EmphasisTitle
		}
		if len(r.Buttons) > 0 {
			b, err := encodeButtons(r.Buttons)
			if err != nil {
				return nil, fmt.Errorf("aligo: recipient %d: encode buttons: %w", i, err)
			}
			form["button"+n] = b
		}
		if isFailover {
			fsubject := r.Fallback.Subject
			if fsubject == "" {
				fsubject = subject
			}
			form["fsubject"+n] = fsubject
			form["fmessage"+n] = r.Fallback.Content
		}
	}
	return form, nil
}

// button is Aligo's JSON form of a button.
type button struct {
	Name         string `json:"name"`
	LinkType     string `json:"linkType"`
	LinkTypeName string `json:"linkTypeName,omitempty"`
	LinkMo       string `json:"linkMo,omitempty"`
	LinkPc       string `json:"linkPc,omitempty"`
	LinkIos      string `json:"linkIos,omitempty"`
	LinkAnd      string `json:"linkAnd,omitempty"`
}

var _buttonTypeNames = map[goalimtalk.ButtonType]string{
	goalimtalk.ButtonDeliveryTracking: "배송조회",
	goalimtalk.ButtonWebLink:          "웹링크",
	goalimtalk.ButtonAppLink:          "앱링크",
	goalimtalk.ButtonBotKeyword:       "봇키워드",
	goalimtalk.ButtonMessageDelivery:  "메시지전달",
	goalimtalk.ButtonConsultation:     "상담톡전환",
	goalimtalk.ButtonBotTransfer:      "봇전환",
	goalimtalk.ButtonAddChannel:       "채널 추가",
}

func encodeButtons(bs []goalimtalk.Button) (string, error) {
	out := struct {
		Button []button `json:"button"`
	}{Button: make([]button, 0, len(bs))}
	for _, b := range bs {
		out.Button = append(out.Button, button{
			Name:         b.Name,
			LinkType:     string(b.Type),
			LinkTypeName: _buttonTypeNames[b.Type],
			LinkMo:       b.MobileURL,
			LinkPc:       b.PCURL,
			LinkIos:      b.IOSScheme,
			LinkAnd:      b.AndroidScheme,
		})
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// CancelReservation cancels a scheduled send before it goes out. mid is the
// MessageID returned by [Client.Send].
func (c *Client) CancelReservation(ctx context.Context, mid string) error {
	if mid == "" {
		return errors.New("aligo: cancel: mid is required")
	}
	return c.call(ctx, "/cancel/", map[string]string{"mid": mid}, true, nil)
}
