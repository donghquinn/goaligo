# goalimtalk

**English** | [한국어](./README.ko.md)

[![Go Reference](https://pkg.go.dev/badge/github.com/donghquinn/goalimtalk.svg)](https://pkg.go.dev/github.com/donghquinn/goalimtalk)
[![CI](https://github.com/donghquinn/goalimtalk/actions/workflows/ci.yml/badge.svg)](https://github.com/donghquinn/goalimtalk/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/donghquinn/goalimtalk/graph/badge.svg)](https://codecov.io/gh/donghquinn/goalimtalk)

A Go library for sending Kakao AlimTalk (카카오 알림톡) messages through the provider you choose.

Your code depends on one small interface, `goalimtalk.Sender`. Each provider is a subpackage that implements it, so you can switch providers by changing one constructor call.

| Package | What it does |
| --- | --- |
| [`goalimtalk`](https://pkg.go.dev/github.com/donghquinn/goalimtalk) | Shared types (`Message`, `Recipient`, `Button`, `Result`), validation, and the `Sender` interface |
| [`goalimtalk/aligo`](https://pkg.go.dev/github.com/donghquinn/goalimtalk/aligo) | [Aligo](https://smartsms.aligo.in) provider: send, cancel reservation, list templates, check balance |
| [`goalimtalk/goalimtalktest`](https://pkg.go.dev/github.com/donghquinn/goalimtalk/goalimtalktest) | In-memory `Recorder` for testing code that sends messages |

The library uses only the standard library and needs Go 1.22 or later.

## Install

```sh
go get github.com/donghquinn/goalimtalk
```

## Usage

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/donghquinn/goalimtalk"
	"github.com/donghquinn/goalimtalk/aligo"
)

func main() {
	client, err := aligo.New(aligo.Config{
		APIKey:      os.Getenv("ALIGO_API_KEY"),
		UserID:      os.Getenv("ALIGO_USER_ID"),
		SenderKey:   os.Getenv("ALIGO_SENDER_KEY"), // 발신프로필 키
		SenderPhone: "0212345678",                  // 등록된 발신번호
	})
	if err != nil {
		log.Fatal(err)
	}

	var sender goalimtalk.Sender = client // pick any provider here

	res, err := sender.Send(context.Background(), &goalimtalk.Message{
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
			// Sent as SMS/LMS if AlimTalk can't be delivered.
			Fallback: &goalimtalk.Fallback{Content: "[예시상점] 주문이 접수되었습니다."},
		}},
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("accepted %d, message id %s", res.Accepted, res.MessageID)
}
```

`Content` must be the approved template text with its variables filled in. Kakao rejects a message that doesn't match its template.

Set `Message.ScheduledAt` to schedule a send for later. Aligo reads the time in KST, and the library converts it for you.

### Aligo

- **Tokens.** The client creates an API token on first use and renews it before it expires, 30 minutes by default. Use `aligo.WithTokenTTL` to change the lifetime, or `aligo.WithToken` to supply your own token.
- **Test mode.** `aligo.WithTestMode(true)` sets Aligo's `testMode=Y`. Aligo validates and records the request, but doesn't deliver or charge for it.
- **Limits.** One request can have up to 500 recipients (`aligo.MaxRecipients`). If any recipient has a `Fallback`, every recipient must have one.
- **Errors.** When Aligo rejects a call, you get an `*aligo.APIError` with its result code and message. A non-2xx HTTP status returns an `*aligo.HTTPError`. Check for both with `errors.As`. A message that fails validation returns an error that wraps `goalimtalk.ErrInvalidMessage`, and no request is sent.
- **IP allowlist.** Aligo only accepts calls from IP addresses registered in its console.
- **More calls.** `client.CancelReservation`, `client.Templates`, `client.Remaining` and `client.CreateToken`.

### Testing your code

```go
var rec goalimtalktest.Recorder
svc := NewOrderService(&rec) // takes a goalimtalk.Sender

svc.PlaceOrder(ctx, order)

msgs := rec.Messages()
// assert on msgs[0].TemplateCode, msgs[0].Recipients[0].Content, ...
```

`rec.FailWith(err)` makes later sends fail, so you can test your error handling.

## Adding a provider

A provider is a subpackage with a client that implements `goalimtalk.Sender`:

1. Call `msg.Validate()` first, then apply the provider's own limits.
2. Map `Message`, `Recipient`, `Button` and `Fallback` to the provider's request format.
3. Return the provider's request ID in `Result.MessageID`, and an exported error type for API errors.
4. Add `var _ goalimtalk.Sender = (*Client)(nil)` and tests that run against an `httptest` server.

Contributions for other providers (Solapi, NHN Cloud, Naver Cloud SENS, and others) are welcome.

## Releasing

Releases are cut by pushing a semver tag from the default branch:

```sh
git tag v1.0.0
git push origin v1.0.0
```

The [release workflow](.github/workflows/release.yml) runs the full CI first. It then creates a GitHub Release and asks proxy.golang.org for the version, so the docs appear on pkg.go.dev within minutes. The release notes come from the matching `## [1.0.0]` section of `CHANGELOG.md`. If there is no such section, GitHub generates them from merged pull requests. A tag with a suffix, such as `v1.1.0-rc.1`, is published as a pre-release. From v2 on, the module path in `go.mod` must end in `/v2`, `/v3` and so on, or the workflow stops.

## Changelog

See [CHANGELOG.md](./CHANGELOG.md).

## License

[MIT](LICENSE)
