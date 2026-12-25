# goalimtalk

[English](./README.md) | **한국어**

[![Go Reference](https://pkg.go.dev/badge/github.com/donghquinn/goalimtalk.svg)](https://pkg.go.dev/github.com/donghquinn/goalimtalk)
[![CI](https://github.com/donghquinn/goalimtalk/actions/workflows/ci.yml/badge.svg)](https://github.com/donghquinn/goalimtalk/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/donghquinn/goalimtalk/graph/badge.svg)](https://codecov.io/gh/donghquinn/goalimtalk)

원하는 발송 대행사를 골라 카카오 알림톡을 보내는 Go 라이브러리입니다.

애플리케이션 코드는 작은 인터페이스 하나, `goalimtalk.Sender`에만 의존합니다. 대행사마다 이 인터페이스를 구현한 하위 패키지가 있으므로, 생성자 호출 한 줄만 바꾸면 대행사를 바꿀 수 있습니다.

| 패키지 | 역할 |
| --- | --- |
| [`goalimtalk`](https://pkg.go.dev/github.com/donghquinn/goalimtalk) | 공통 타입(`Message`, `Recipient`, `Button`, `Result`), 검증, `Sender` 인터페이스 |
| [`goalimtalk/aligo`](https://pkg.go.dev/github.com/donghquinn/goalimtalk/aligo) | [알리고](https://smartsms.aligo.in) 대행사: 발송, 예약 취소, 템플릿 조회, 잔여 건수 조회 |
| [`goalimtalk/goalimtalktest`](https://pkg.go.dev/github.com/donghquinn/goalimtalk/goalimtalktest) | 메시지를 보내는 코드를 테스트할 때 쓰는 메모리 기반 `Recorder` |

표준 라이브러리만 사용하며, Go 1.22 이상이 필요합니다.

## 설치

```sh
go get github.com/donghquinn/goalimtalk
```

## 사용법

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

	var sender goalimtalk.Sender = client // 여기서 어떤 대행사든 고를 수 있습니다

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
			// 알림톡을 전달하지 못하면 SMS/LMS로 대신 보냅니다.
			Fallback: &goalimtalk.Fallback{Content: "[예시상점] 주문이 접수되었습니다."},
		}},
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("accepted %d, message id %s", res.Accepted, res.MessageID)
}
```

`Content`는 반드시 승인된 템플릿 문구에 변수를 채워 넣은 내용이어야 합니다. 템플릿과 다른 메시지는 카카오가 거절합니다.

나중에 보내려면 `Message.ScheduledAt`에 예약 시각을 지정합니다. 알리고는 이 시각을 한국 표준시(KST)로 읽으며, 변환은 라이브러리가 처리합니다.

### 알리고

- **토큰.** 클라이언트는 처음 호출할 때 API 토큰을 발급받고, 만료되기 전에 갱신합니다. 기본 유효 시간은 30분입니다. 유효 시간을 바꾸려면 `aligo.WithTokenTTL`을, 직접 발급한 토큰을 쓰려면 `aligo.WithToken`을 사용합니다.
- **테스트 모드.** `aligo.WithTestMode(true)`는 알리고의 `testMode=Y`를 설정합니다. 알리고가 요청을 검증하고 기록하지만, 실제로 발송하거나 과금하지는 않습니다.
- **제한.** 요청 한 번에 수신자를 최대 500명(`aligo.MaxRecipients`)까지 넣을 수 있습니다. 수신자 중 한 명이라도 `Fallback`이 있으면 모든 수신자에게 `Fallback`이 있어야 합니다.
- **오류.** 알리고가 호출을 거절하면 결과 코드와 메시지가 담긴 `*aligo.APIError`를 반환합니다. HTTP 상태 코드가 2xx가 아니면 `*aligo.HTTPError`를 반환합니다. 둘 다 `errors.As`로 확인합니다. 검증에 실패한 메시지는 `goalimtalk.ErrInvalidMessage`를 감싼 오류를 반환하며, 요청을 보내지 않습니다.
- **IP 허용 목록.** 알리고는 콘솔에 등록된 IP 주소에서 온 호출만 받습니다.
- **그 밖의 호출.** `client.CancelReservation`, `client.Templates`, `client.Remaining`, `client.CreateToken`.

### 내 코드 테스트하기

```go
var rec goalimtalktest.Recorder
svc := NewOrderService(&rec) // goalimtalk.Sender를 받는 서비스

svc.PlaceOrder(ctx, order)

msgs := rec.Messages()
// msgs[0].TemplateCode, msgs[0].Recipients[0].Content 등을 검사합니다
```

`rec.FailWith(err)`를 호출하면 이후의 발송이 실패하므로, 오류 처리 코드를 테스트할 수 있습니다.

## 대행사 추가하기

대행사는 `goalimtalk.Sender`를 구현한 클라이언트를 가진 하위 패키지입니다.

1. 먼저 `msg.Validate()`를 호출한 뒤, 대행사 고유의 제한을 검사합니다.
2. `Message`, `Recipient`, `Button`, `Fallback`을 대행사의 요청 형식으로 변환합니다.
3. 대행사의 요청 ID를 `Result.MessageID`로 반환하고, API 오류용으로 공개(exported) 오류 타입을 제공합니다.
4. `var _ goalimtalk.Sender = (*Client)(nil)`과, `httptest` 서버를 상대로 실행하는 테스트를 추가합니다.

다른 대행사(솔라피, NHN Cloud, 네이버 클라우드 SENS 등)를 지원하는 기여를 환영합니다.

## 릴리스

기본 브랜치에서 semver 태그를 푸시하면 릴리스됩니다.

```sh
git tag v1.0.0
git push origin v1.0.0
```

[릴리스 워크플로](.github/workflows/release.yml)는 먼저 전체 CI를 실행합니다. 그다음 GitHub Release를 만들고 proxy.golang.org에 해당 버전을 요청하므로, 몇 분 안에 pkg.go.dev에 문서가 올라옵니다. 릴리스 노트는 `CHANGELOG.md`에서 버전이 일치하는 `## [1.0.0]` 섹션을 사용합니다. 그런 섹션이 없으면 GitHub가 병합된 풀 리퀘스트로 노트를 생성합니다. `v1.1.0-rc.1`처럼 접미사가 붙은 태그는 프리릴리스로 게시됩니다. v2부터는 `go.mod`의 모듈 경로가 반드시 `/v2`, `/v3` 등으로 끝나야 하며, 그렇지 않으면 워크플로가 중단됩니다.

## 변경 이력

변경 사항은 [CHANGELOG.md](./CHANGELOG.md)(영문)를 참고하세요.

## 라이선스

[MIT](LICENSE) 라이선스를 따릅니다. LICENSE 파일은 영문 원본입니다.
