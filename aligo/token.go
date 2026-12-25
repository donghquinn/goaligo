package aligo

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

// CreateToken issues a new API token valid for ttl, rounded down to whole
// seconds. Most callers don't need it: the client manages tokens itself.
func (c *Client) CreateToken(ctx context.Context, ttl time.Duration) (string, error) {
	n, unit := tokenPeriod(ttl)
	if n < 1 {
		return "", fmt.Errorf("aligo: token ttl must be at least 1s, got %s", ttl)
	}
	endpoint := "/token/create/" + strconv.FormatInt(n, 10) + "/" + unit + "/"
	var resp struct {
		Token string `json:"token"`
	}
	if err := c.call(ctx, endpoint, nil, false, &resp); err != nil {
		return "", err
	}
	if resp.Token == "" {
		return "", fmt.Errorf("aligo: %s: response has no token", endpoint)
	}
	return resp.Token, nil
}

// tokenPeriod expresses d in the largest of Aligo's units (h, i, s) that
// divides it exactly.
func tokenPeriod(d time.Duration) (int64, string) {
	switch {
	case d >= time.Hour && d%time.Hour == 0:
		return int64(d / time.Hour), "h"
	case d >= time.Minute && d%time.Minute == 0:
		return int64(d / time.Minute), "i"
	default:
		return int64(d / time.Second), "s"
	}
}

// authToken returns the static token, or a cached token that is still
// valid, creating a new one when needed.
func (c *Client) authToken(ctx context.Context) (string, error) {
	if c.opts.staticToken != "" {
		return c.opts.staticToken, nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.token != "" && c.opts.now().Before(c.tokenExp) {
		return c.token, nil
	}
	issued := c.opts.now()
	tok, err := c.CreateToken(ctx, c.opts.tokenTTL)
	if err != nil {
		return "", fmt.Errorf("create token: %w", err)
	}
	c.token = tok
	c.tokenExp = issued.Add(c.opts.tokenTTL - renewMargin(c.opts.tokenTTL))
	return tok, nil
}

// renewMargin is how long before expiry a token is replaced: a tenth of its
// lifetime, at most one minute.
func renewMargin(ttl time.Duration) time.Duration {
	return min(ttl/10, time.Minute)
}
