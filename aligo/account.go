package aligo

import (
	"context"
	"errors"
)

// Remaining is how many messages of each kind the account balance covers.
type Remaining struct {
	SMS             int
	LMS             int
	MMS             int
	AlimTalk        int
	FriendTalkText  int
	FriendTalkImage int
}

// Remaining reports how many messages the current balance can still send.
func (c *Client) Remaining(ctx context.Context) (*Remaining, error) {
	var resp struct {
		List struct {
			SMS flexInt `json:"SMS_CNT"`
			LMS flexInt `json:"LMS_CNT"`
			MMS flexInt `json:"MMS_CNT"`
			ALT flexInt `json:"ALT_CNT"`
			FTS flexInt `json:"FTS_CNT"`
			FTI flexInt `json:"FTI_CNT"`
		} `json:"list"`
	}
	if err := c.call(ctx, "/heartinfo/", nil, true, &resp); err != nil {
		return nil, err
	}
	l := resp.List
	return &Remaining{
		SMS:             int(l.SMS),
		LMS:             int(l.LMS),
		MMS:             int(l.MMS),
		AlimTalk:        int(l.ALT),
		FriendTalkText:  int(l.FTS),
		FriendTalkImage: int(l.FTI),
	}, nil
}

// Template is an AlimTalk template registered with the sender profile.
type Template struct {
	Code    string
	Name    string
	Content string
	// EmphasisType is "NONE", "TEXT" or "IMAGE".
	EmphasisType string
	Title        string
	Subtitle     string
	// Status is the template's service status, such as "R" (ready).
	Status string
	// InspectionStatus is Kakao's review state: "REG", "REQ", "APR" or "REJ".
	InspectionStatus string
	Buttons          []TemplateButton
}

// TemplateButton is a button registered with a [Template].
type TemplateButton struct {
	Name          string
	LinkType      string
	MobileURL     string
	PCURL         string
	IOSScheme     string
	AndroidScheme string
}

// Templates lists the templates of the configured sender profile. When code
// is not empty only that template is returned.
func (c *Client) Templates(ctx context.Context, code string) ([]Template, error) {
	if c.cfg.SenderKey == "" {
		return nil, errors.New("aligo: config: sender key is required to list templates")
	}
	form := map[string]string{"senderkey": c.cfg.SenderKey}
	if code != "" {
		form["tpl_code"] = code
	}
	var resp struct {
		List []struct {
			Code             string `json:"templtCode"`
			Name             string `json:"templtName"`
			Content          string `json:"templtContent"`
			EmphasisType     string `json:"templateEmType"`
			Title            string `json:"templtTitle"`
			Subtitle         string `json:"templtSubtitle"`
			Status           string `json:"status"`
			InspectionStatus string `json:"inspStatus"`
			Buttons          []struct {
				Name     string `json:"name"`
				LinkType string `json:"linkType"`
				LinkMo   string `json:"linkMo"`
				LinkPc   string `json:"linkPc"`
				LinkIos  string `json:"linkIos"`
				LinkAnd  string `json:"linkAnd"`
			} `json:"buttons"`
		} `json:"list"`
	}
	if err := c.call(ctx, "/template/list/", form, true, &resp); err != nil {
		return nil, err
	}
	out := make([]Template, 0, len(resp.List))
	for _, t := range resp.List {
		tpl := Template{
			Code:             t.Code,
			Name:             t.Name,
			Content:          t.Content,
			EmphasisType:     t.EmphasisType,
			Title:            t.Title,
			Subtitle:         t.Subtitle,
			Status:           t.Status,
			InspectionStatus: t.InspectionStatus,
			Buttons:          make([]TemplateButton, 0, len(t.Buttons)),
		}
		for _, b := range t.Buttons {
			tpl.Buttons = append(tpl.Buttons, TemplateButton{
				Name:          b.Name,
				LinkType:      b.LinkType,
				MobileURL:     b.LinkMo,
				PCURL:         b.LinkPc,
				IOSScheme:     b.LinkIos,
				AndroidScheme: b.LinkAnd,
			})
		}
		out = append(out, tpl)
	}
	return out, nil
}
