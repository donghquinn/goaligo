// Package aligo implements [goalimtalk.Sender] for Aligo (알리고), a Kakao
// AlimTalk dealer, using its Kakao API (https://kakaoapi.aligo.in/akv10/).
//
// Create a [Client] with [New] and use it directly, or through the
// provider-neutral [goalimtalk.Sender] interface:
//
//	client, err := aligo.New(aligo.Config{
//		APIKey:      os.Getenv("ALIGO_API_KEY"),
//		UserID:      os.Getenv("ALIGO_USER_ID"),
//		SenderKey:   os.Getenv("ALIGO_SENDER_KEY"),
//		SenderPhone: "0212345678",
//	})
//
// Aligo authenticates each call with an API key, a user ID and a short-lived
// token. The client creates the token on first use and renews it before it
// expires, so callers never handle it unless they pass one with [WithToken].
//
// Aligo only accepts calls from IP addresses registered in its console.
package aligo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"sync"
	"time"
)

// DefaultBaseURL is the root of Aligo's Kakao API.
const DefaultBaseURL = "https://kakaoapi.aligo.in/akv10"

const (
	_defaultTimeout  = 10 * time.Second
	_defaultTokenTTL = 30 * time.Minute
	// _maxResponseSize bounds how much of a response body is read.
	_maxResponseSize = 4 << 20
)

// Config holds the credentials and identity used for every request.
type Config struct {
	// APIKey is the key issued in the Aligo console. Required.
	APIKey string
	// UserID is the Aligo account ID. Required.
	UserID string
	// SenderKey is the Kakao channel's sender profile key (발신프로필 키).
	// Required to send messages and list templates.
	SenderKey string
	// SenderPhone is the registered caller number (발신자 연락처), also used
	// for SMS fallback. Required to send messages.
	SenderPhone string
}

// Client calls the Aligo Kakao API. It is safe for concurrent use.
type Client struct {
	cfg  Config
	opts options

	mu       sync.Mutex // guards token and tokenExp
	token    string
	tokenExp time.Time
}

// New returns a client for cfg. It makes no network calls.
func New(cfg Config, opts ...Option) (*Client, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("aligo: api key is required")
	}
	if cfg.UserID == "" {
		return nil, errors.New("aligo: user id is required")
	}
	o := options{
		baseURL:    DefaultBaseURL,
		httpClient: &http.Client{Timeout: _defaultTimeout},
		tokenTTL:   _defaultTokenTTL,
		now:        time.Now,
	}
	for _, opt := range opts {
		opt.apply(&o)
	}
	if o.httpClient == nil {
		return nil, errors.New("aligo: http client is nil")
	}
	if o.tokenTTL < time.Second {
		return nil, fmt.Errorf("aligo: token ttl must be at least 1s, got %s", o.tokenTTL)
	}
	o.baseURL = strings.TrimRight(o.baseURL, "/")
	return &Client{cfg: cfg, opts: o}, nil
}

// APIError is an error reported by Aligo in a response body: a non-zero
// result code and its message.
type APIError struct {
	// Endpoint is the API path that failed, such as "/alimtalk/send/".
	Endpoint string
	// Code is Aligo's result code; 0 means success, negative values are errors.
	Code int
	// Message is Aligo's description of the error, usually in Korean.
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("aligo: %s: code %d: %s", e.Endpoint, e.Code, e.Message)
}

// HTTPError reports a response with a non-2xx status code.
type HTTPError struct {
	Endpoint   string
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("aligo: %s: http status %d", e.Endpoint, e.StatusCode)
}

// envelope is the part every Aligo response shares.
type envelope struct {
	Code    flexInt `json:"code"`
	Message string  `json:"message"`
}

// call posts form to endpoint with credentials, and decodes the JSON
// response into out, which must embed or include the envelope fields.
// When withToken is true a valid token is added first.
func (c *Client) call(ctx context.Context, endpoint string, form map[string]string, withToken bool, out any) error {
	fields := make(map[string]string, len(form)+3)
	for k, v := range form {
		fields[k] = v
	}
	fields["apikey"] = c.cfg.APIKey
	fields["userid"] = c.cfg.UserID
	if withToken {
		tok, err := c.authToken(ctx)
		if err != nil {
			return err
		}
		fields["token"] = tok
	}

	body, contentType, err := encodeMultipart(fields)
	if err != nil {
		return fmt.Errorf("aligo: %s: encode form: %w", endpoint, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.opts.baseURL+endpoint, body)
	if err != nil {
		return fmt.Errorf("aligo: %s: %w", endpoint, err)
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "application/json")

	resp, err := c.opts.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("aligo: %s: %w", endpoint, err)
	}
	// The body is fully read below; a close error can't change the result.
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, _maxResponseSize))
	if err != nil {
		return fmt.Errorf("aligo: %s: read response: %w", endpoint, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &HTTPError{Endpoint: endpoint, StatusCode: resp.StatusCode, Body: string(raw)}
	}

	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("aligo: %s: decode response: %w", endpoint, err)
	}
	if env.Code != 0 {
		return &APIError{Endpoint: endpoint, Code: int(env.Code), Message: env.Message}
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("aligo: %s: decode response: %w", endpoint, err)
	}
	return nil
}

func encodeMultipart(fields map[string]string) (io.Reader, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := w.WriteField(k, v); err != nil {
			return nil, "", err
		}
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return &buf, w.FormDataContentType(), nil
}
