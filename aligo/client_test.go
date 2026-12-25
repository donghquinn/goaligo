package aligo

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeAligo is an httptest server standing in for the Aligo API. It replies
// to each path with a canned body and records every request's form fields.
type fakeAligo struct {
	t   *testing.T
	srv *httptest.Server

	mu        sync.Mutex
	responses map[string]fakeResponse // keyed by path prefix
	requests  []fakeRequest
}

type fakeResponse struct {
	status int
	body   string
}

type fakeRequest struct {
	path   string
	fields map[string]string
}

func newFakeAligo(t *testing.T) *fakeAligo {
	t.Helper()
	f := &fakeAligo{
		t: t,
		responses: map[string]fakeResponse{
			"/token/create/": {body: `{"code":0,"message":"ok","token":"tok-1"}`},
		},
	}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeAligo) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		f.t.Errorf("method = %s, want POST", r.Method)
	}
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		f.t.Errorf("parse multipart form: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	fields := make(map[string]string, len(r.MultipartForm.Value))
	for k, v := range r.MultipartForm.Value {
		fields[k] = v[0]
	}

	f.mu.Lock()
	f.requests = append(f.requests, fakeRequest{path: r.URL.Path, fields: fields})
	resp, ok := f.lookup(r.URL.Path)
	f.mu.Unlock()

	if !ok {
		http.NotFound(w, r)
		return
	}
	if resp.status != 0 {
		w.WriteHeader(resp.status)
	}
	_, _ = w.Write([]byte(resp.body))
}

// lookup finds the response with the longest matching prefix. f.mu is held.
func (f *fakeAligo) lookup(path string) (fakeResponse, bool) {
	var (
		best    fakeResponse
		bestLen = -1
	)
	for prefix, resp := range f.responses {
		if strings.HasPrefix(path, prefix) && len(prefix) > bestLen {
			best, bestLen = resp, len(prefix)
		}
	}
	return best, bestLen >= 0
}

func (f *fakeAligo) respond(prefix string, status int, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.responses[prefix] = fakeResponse{status: status, body: body}
}

// requestsTo returns the recorded requests whose path starts with prefix.
func (f *fakeAligo) requestsTo(prefix string) []fakeRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []fakeRequest
	for _, r := range f.requests {
		if strings.HasPrefix(r.path, prefix) {
			out = append(out, r)
		}
	}
	return out
}

func testConfig() Config {
	return Config{
		APIKey:      "key",
		UserID:      "user",
		SenderKey:   "sender-key",
		SenderPhone: "0212345678",
	}
}

func newTestClient(t *testing.T, f *fakeAligo, opts ...Option) *Client {
	t.Helper()
	c, err := New(testConfig(), append([]Option{WithBaseURL(f.srv.URL + "/")}, opts...)...)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return c
}

func TestNew(t *testing.T) {
	tests := []struct {
		name       string
		giveConfig Config
		giveOpts   []Option
		wantErr    bool
	}{
		{name: "valid", giveConfig: testConfig()},
		{name: "credentials only", giveConfig: Config{APIKey: "k", UserID: "u"}},
		{name: "missing api key", giveConfig: Config{UserID: "u"}, wantErr: true},
		{name: "missing user id", giveConfig: Config{APIKey: "k"}, wantErr: true},
		{name: "nil http client", giveConfig: testConfig(), giveOpts: []Option{WithHTTPClient(nil)}, wantErr: true},
		{name: "token ttl too short", giveConfig: testConfig(), giveOpts: []Option{WithTokenTTL(time.Millisecond)}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.giveConfig, tt.giveOpts...)
			if gotErr := err != nil; gotErr != tt.wantErr {
				t.Fatalf("New() error = %v, want error %t", err, tt.wantErr)
			}
		})
	}
}

func TestClientCall(t *testing.T) {
	tests := []struct {
		name       string
		giveStatus int
		giveBody   string
		wantAPI    *APIError
		wantHTTP   int
	}{
		{
			name:     "api error with numeric code",
			giveBody: `{"code":-101,"message":"인증오류"}`,
			wantAPI:  &APIError{Endpoint: "/heartinfo/", Code: -101, Message: "인증오류"},
		},
		{
			name:     "api error with string code",
			giveBody: `{"code":"-99","message":"bad"}`,
			wantAPI:  &APIError{Endpoint: "/heartinfo/", Code: -99, Message: "bad"},
		},
		{
			name:       "http error",
			giveStatus: http.StatusInternalServerError,
			giveBody:   "oops",
			wantHTTP:   http.StatusInternalServerError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeAligo(t)
			f.respond("/heartinfo/", tt.giveStatus, tt.giveBody)
			c := newTestClient(t, f)

			_, err := c.Remaining(context.Background())

			if tt.wantAPI != nil {
				var got *APIError
				if !errors.As(err, &got) {
					t.Fatalf("Remaining() error = %v, want *APIError", err)
				}
				if *got != *tt.wantAPI {
					t.Errorf("APIError = %+v, want %+v", *got, *tt.wantAPI)
				}
				return
			}
			var got *HTTPError
			if !errors.As(err, &got) {
				t.Fatalf("Remaining() error = %v, want *HTTPError", err)
			}
			if got.StatusCode != tt.wantHTTP {
				t.Errorf("StatusCode = %d, want %d", got.StatusCode, tt.wantHTTP)
			}
		})
	}
}

func TestClientCallSendsCredentials(t *testing.T) {
	f := newFakeAligo(t)
	f.respond("/heartinfo/", 0, `{"code":0,"message":"","list":{}}`)
	c := newTestClient(t, f)

	if _, err := c.Remaining(context.Background()); err != nil {
		t.Fatalf("Remaining() error = %v", err)
	}

	reqs := f.requestsTo("/heartinfo/")
	if len(reqs) != 1 {
		t.Fatalf("got %d heartinfo requests, want 1", len(reqs))
	}
	got := reqs[0].fields
	want := map[string]string{"apikey": "key", "userid": "user", "token": "tok-1"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("field %s = %q, want %q", k, got[k], v)
		}
	}
}
