package aligo

import (
	"net/http"
	"time"
)

type options struct {
	baseURL     string
	httpClient  *http.Client
	staticToken string
	tokenTTL    time.Duration
	isTestMode  bool
	now         func() time.Time
}

// Option configures a [Client].
type Option interface {
	apply(*options)
}

type httpClientOption struct{ c *http.Client }

func (o httpClientOption) apply(opts *options) { opts.httpClient = o.c }

// WithHTTPClient sets the HTTP client used for requests. The default client
// has a 10 second timeout.
func WithHTTPClient(c *http.Client) Option { return httpClientOption{c: c} }

type baseURLOption string

func (o baseURLOption) apply(opts *options) { opts.baseURL = string(o) }

// WithBaseURL overrides [DefaultBaseURL], for example to point at a test
// server.
func WithBaseURL(u string) Option { return baseURLOption(u) }

type tokenOption string

func (o tokenOption) apply(opts *options) { opts.staticToken = string(o) }

// WithToken makes the client use token as is, instead of creating and
// renewing tokens itself.
func WithToken(token string) Option { return tokenOption(token) }

type tokenTTLOption time.Duration

func (o tokenTTLOption) apply(opts *options) { opts.tokenTTL = time.Duration(o) }

// WithTokenTTL sets how long tokens the client creates stay valid. The
// default is 30 minutes; the minimum is one second.
func WithTokenTTL(d time.Duration) Option { return tokenTTLOption(d) }

type testModeOption bool

func (o testModeOption) apply(opts *options) { opts.isTestMode = bool(o) }

// WithTestMode sets Aligo's testMode flag on sends: requests are validated
// and recorded but no message is delivered or charged.
func WithTestMode(enabled bool) Option { return testModeOption(enabled) }

type clockOption func() time.Time

func (o clockOption) apply(opts *options) { opts.now = o }

// withClock replaces time.Now, for tests.
func withClock(now func() time.Time) Option { return clockOption(now) }
