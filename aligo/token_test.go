package aligo

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestTokenPeriod(t *testing.T) {
	tests := []struct {
		name     string
		give     time.Duration
		wantN    int64
		wantUnit string
	}{
		{name: "hours", give: 2 * time.Hour, wantN: 2, wantUnit: "h"},
		{name: "minutes", give: 30 * time.Minute, wantN: 30, wantUnit: "i"},
		{name: "mixed falls back to minutes", give: 90 * time.Minute, wantN: 90, wantUnit: "i"},
		{name: "seconds", give: 45 * time.Second, wantN: 45, wantUnit: "s"},
		{name: "sub-second truncates", give: 1500 * time.Millisecond, wantN: 1, wantUnit: "s"},
		{name: "below one second", give: time.Millisecond, wantN: 0, wantUnit: "s"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotN, gotUnit := tokenPeriod(tt.give)
			if gotN != tt.wantN || gotUnit != tt.wantUnit {
				t.Errorf("tokenPeriod(%s) = %d, %q, want %d, %q", tt.give, gotN, gotUnit, tt.wantN, tt.wantUnit)
			}
		})
	}
}

func TestClientCreateToken(t *testing.T) {
	f := newFakeAligo(t)
	c := newTestClient(t, f)

	got, err := c.CreateToken(context.Background(), 30*time.Minute)
	if err != nil {
		t.Fatalf("CreateToken() error = %v", err)
	}
	if got != "tok-1" {
		t.Errorf("CreateToken() = %q, want %q", got, "tok-1")
	}
	reqs := f.requestsTo("/token/create/")
	if len(reqs) != 1 || reqs[0].path != "/token/create/30/i/" {
		t.Fatalf("token requests = %+v, want one to /token/create/30/i/", reqs)
	}
}

func TestClientCreateTokenEmpty(t *testing.T) {
	f := newFakeAligo(t)
	f.respond("/token/create/", 0, `{"code":0,"message":"ok"}`)
	c := newTestClient(t, f)

	if _, err := c.CreateToken(context.Background(), time.Minute); err == nil {
		t.Fatal("CreateToken() error = nil, want error for missing token")
	}
}

// fakeClock is a settable clock safe for concurrent reads.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func TestClientAuthTokenCachesAndRenews(t *testing.T) {
	f := newFakeAligo(t)
	clock := &fakeClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	c := newTestClient(t, f, WithTokenTTL(10*time.Minute), withClock(clock.Now))
	ctx := context.Background()

	for range 3 {
		if _, err := c.authToken(ctx); err != nil {
			t.Fatalf("authToken() error = %v", err)
		}
	}
	if got := len(f.requestsTo("/token/create/")); got != 1 {
		t.Fatalf("token requests after reuse = %d, want 1", got)
	}

	// Renewal margin is one minute for a 10 minute token.
	clock.Advance(9*time.Minute - time.Second)
	if _, err := c.authToken(ctx); err != nil {
		t.Fatalf("authToken() error = %v", err)
	}
	if got := len(f.requestsTo("/token/create/")); got != 1 {
		t.Fatalf("token requests before margin = %d, want 1", got)
	}

	clock.Advance(time.Second)
	if _, err := c.authToken(ctx); err != nil {
		t.Fatalf("authToken() error = %v", err)
	}
	if got := len(f.requestsTo("/token/create/")); got != 2 {
		t.Fatalf("token requests after margin = %d, want 2", got)
	}
}

func TestClientAuthTokenConcurrent(t *testing.T) {
	f := newFakeAligo(t)
	c := newTestClient(t, f)

	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.authToken(context.Background()); err != nil {
				t.Errorf("authToken() error = %v", err)
			}
		}()
	}
	wg.Wait()

	if got := len(f.requestsTo("/token/create/")); got != 1 {
		t.Errorf("token requests = %d, want 1", got)
	}
}

func TestClientAuthTokenStatic(t *testing.T) {
	f := newFakeAligo(t)
	c := newTestClient(t, f, WithToken("static"))

	got, err := c.authToken(context.Background())
	if err != nil {
		t.Fatalf("authToken() error = %v", err)
	}
	if got != "static" {
		t.Errorf("authToken() = %q, want %q", got, "static")
	}
	if n := len(f.requestsTo("/token/create/")); n != 0 {
		t.Errorf("token requests = %d, want 0", n)
	}
}

func TestRenewMargin(t *testing.T) {
	tests := []struct {
		name string
		give time.Duration
		want time.Duration
	}{
		{name: "short ttl uses a tenth", give: 5 * time.Minute, want: 30 * time.Second},
		{name: "long ttl capped at a minute", give: time.Hour, want: time.Minute},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := renewMargin(tt.give); got != tt.want {
				t.Errorf("renewMargin(%s) = %s, want %s", tt.give, got, tt.want)
			}
		})
	}
}
