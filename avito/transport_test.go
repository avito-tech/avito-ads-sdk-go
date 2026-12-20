package avito

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"unicode/utf8"
)

const balancePath = "/ads/v1/account/123456789/balance"

func TestSuccessParsesBodyAndPointBalance(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("test-token"))
	ts.on("GET", balancePath, jsonHandler(200,
		map[string]any{"balance": 15000, "bonusBalance": 500},
		map[string]string{"Api-Point-Balance": "4231"}))

	c := newTestClient(t, ts)
	bal, err := c.Account.GetBalance(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if bal.Balance != 15000 || bal.BonusBalance != 500 {
		t.Errorf("balance = %+v", bal)
	}
	last := ts.requests[len(ts.requests)-1]
	if last.Auth != "Bearer test-token" {
		t.Errorf("auth = %q", last.Auth)
	}
}

func TestGetBalanceIncompleteResponse(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
	}{
		{"empty", ""},
		{"partialJSON", `{"balance":`},
		{"validJSON", `{"balance":77}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ts := newTestServer()
			defer ts.close()
			ts.on("POST", "/token", tokenHandler("t"))
			ts.on("GET", balancePath, jsonHandler(200, tc.body, map[string]string{"Content-Length": "100"}))

			c := newTestClient(t, ts)
			bal, err := c.Account.GetBalance(context.Background())
			if bal != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("GetBalance = (%+v, %v), want (nil, unexpected EOF)", bal, err)
			}
		})
	}
}

func TestIncompleteTokenResponseIsNotCached(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", jsonHandler(200, `{"access_token":"test"}`, map[string]string{"Content-Length": "100"}))

	c := newTestClient(t, ts)
	_, err := c.Account.GetBalance(context.Background())
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("GetBalance error = %v, want unexpected EOF", err)
	}
	if _, _, ok := c.cfg.tokenStorage.Get(c.cfg.cacheKey()); ok {
		t.Error("токен из неполного ответа попал в кэш")
	}
}

func TestReadErrorPreservesPointBalance(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("GET", balancePath, jsonHandler(200, "", map[string]string{
		"Content-Length": "100", "Api-Point-Balance": "42",
	}))

	c := newTestClient(t, ts)
	points, err := c.tr.do(context.Background(), "GET", c.Account.accountPath("balance"), nil, nil)
	if points != 42 || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("do = (%d, %v), want (42, unexpected EOF)", points, err)
	}
}

func TestErrorStatusMapsToTypedError(t *testing.T) {
	cases := []struct {
		status int
		check  func(error) bool
	}{
		{400, IsBadRequest},
		{403, IsAccessDenied},
		{404, IsNotFound},
		{500, IsServerError},
	}
	for _, tc := range cases {
		ts := newTestServer()
		ts.on("POST", "/token", tokenHandler("t"))
		ts.on("GET", balancePath, jsonHandler(tc.status,
			map[string]any{"code": "e", "message": "msg"}, nil))
		c, _ := NewClient("cid", "secret", 123456789,
			WithHTTPClient(&http.Client{Transport: &rewriteTransport{target: ts.srv.URL}}),
			WithRetryBaseWait(0), WithMaxRetries(0))
		_, err := c.Account.GetBalance(context.Background())
		if err == nil || !tc.check(err) {
			t.Errorf("status %d: unexpected err %v", tc.status, err)
		}
		ts.close()
	}
}

func TestErrorCarriesCodeAndMessage(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("GET", balancePath, jsonHandler(400,
		map[string]any{"code": "bad_request", "message": "Плохой запрос"}, nil))
	c := newTestClient(t, ts)
	_, err := c.Account.GetBalance(context.Background())
	var apiErr *APIError
	if !asAPIError(err, &apiErr) {
		t.Fatalf("ожидался *APIError, получено %v", err)
	}
	if apiErr.Code != "bad_request" || apiErr.StatusCode != 400 || apiErr.Message != "Плохой запрос" {
		t.Errorf("apiErr = %+v", apiErr)
	}
}

func TestRateLimitRetryAfter(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("GET", balancePath, jsonHandler(429,
		map[string]any{"message": "too many"}, map[string]string{"Retry-After": "7"}))
	c, _ := NewClient("cid", "secret", 123456789,
		WithHTTPClient(&http.Client{Transport: &rewriteTransport{target: ts.srv.URL}}),
		WithRetryBaseWait(0), WithMaxRetries(0))
	_, err := c.Account.GetBalance(context.Background())
	var apiErr *APIError
	if !asAPIError(err, &apiErr) || !IsRateLimit(err) {
		t.Fatalf("ожидался RateLimit, получено %v", err)
	}
	if apiErr.RetryAfter != 7 {
		t.Errorf("retryAfter = %d", apiErr.RetryAfter)
	}
}

func TestRefreshesTokenAndRetriesOn401(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	// Первый токен, затем 401, затем второй токен, затем успех.
	ts.enqueue("POST", "/token", tokenHandler("tok-1"))
	ts.enqueue("GET", balancePath, jsonHandler(401, map[string]any{"message": "expired"}, nil))
	ts.enqueue("POST", "/token", tokenHandler("tok-2"))
	ts.enqueue("GET", balancePath, jsonHandler(200, map[string]any{"balance": 777}, nil))

	c := newTestClient(t, ts)
	bal, err := c.Account.GetBalance(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if bal.Balance != 777 {
		t.Errorf("balance = %d", bal.Balance)
	}
	last := ts.requests[len(ts.requests)-1]
	if last.Auth != "Bearer tok-2" {
		t.Errorf("последний запрос должен идти с обновлённым токеном, получено %q", last.Auth)
	}
}

func TestPersistent401ReturnsAuthError(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.enqueue("POST", "/token", tokenHandler("tok-1"))
	ts.enqueue("GET", balancePath, jsonHandler(401, map[string]any{"message": "no"}, nil))
	ts.enqueue("POST", "/token", tokenHandler("tok-2"))
	ts.enqueue("GET", balancePath, jsonHandler(401, map[string]any{"message": "no"}, nil))
	c := newTestClient(t, ts)
	_, err := c.Account.GetBalance(context.Background())
	if !IsAuthentication(err) {
		t.Errorf("ожидался AuthenticationError, получено %v", err)
	}
}

func TestRetriesOn429ThenSucceeds(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.enqueue("GET", balancePath, jsonHandler(429, map[string]any{"message": "slow"}, nil))
	ts.enqueue("GET", balancePath, jsonHandler(200, map[string]any{"balance": 10}, nil))
	c := newTestClient(t, ts)
	bal, err := c.Account.GetBalance(context.Background())
	if err != nil || bal.Balance != 10 {
		t.Errorf("bal=%v err=%v", bal, err)
	}
}

func TestRetriesOn503ThenSucceeds(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.enqueue("GET", balancePath, jsonHandler(503, map[string]any{"message": "down"}, nil))
	ts.enqueue("GET", balancePath, jsonHandler(200, map[string]any{"balance": 11}, nil))
	c := newTestClient(t, ts)
	bal, err := c.Account.GetBalance(context.Background())
	if err != nil || bal.Balance != 11 {
		t.Errorf("bal=%v err=%v", bal, err)
	}
}

// asAPIError — обёртка над errors.As для тестов.
func asAPIError(err error, target **APIError) bool {
	for err != nil {
		if e, ok := err.(*APIError); ok {
			*target = e
			return true
		}
		type unwrapper interface{ Unwrap() error }
		if u, ok := err.(unwrapper); ok {
			err = u.Unwrap()
		} else {
			return false
		}
	}
	return false
}

func TestErrorMessageFromBody(t *testing.T) {
	long := strings.Repeat("ошибка ", 200) // 1400 символов
	exact := strings.Repeat("я", maxErrorTextRunes)
	generic := "ошибка API (HTTP 400)"
	cases := []struct {
		name, contentType, body string
		wantCode, wantMessage   string
	}{
		{"json object", "application/json", `{"code":"bad_request","message":"Плохой запрос"}`, "bad_request", "Плохой запрос"},
		{"json without message", "application/json", `{"code":"bad_request"}`, "bad_request", generic},
		{"json empty object", "application/json", `{}`, "", generic},
		{"json null", "application/json", "null\n", "", generic},
		{"json string", "application/json", `"visit goal already exists for this counter"`, "", "visit goal already exists for this counter"},
		{"plain text", "text/plain", "  counter with this domain already exists for this account\n", "", "counter with this domain already exists for this account"},
		{"plain text cyrillic", "text/plain; charset=utf-8", "не передано ни одного поля для обновления", "", "не передано ни одного поля для обновления"},
		{"empty", "text/plain", "", "", generic},
		{"whitespace", "text/plain", " \n\t ", "", generic},
		{"exactly max", "text/plain", exact, "", exact},
		{"too long", "text/plain", long, "", string([]rune(long)[:maxErrorTextRunes-1]) + "…"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ts := newTestServer()
			defer ts.close()
			ts.on("POST", "/token", tokenHandler("t"))
			ts.on("POST", acct+"/pixel/counters", func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", tc.contentType)
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, tc.body)
			})
			c := newTestClient(t, ts)
			_, err := c.Counters.Create(context.Background(), CreateCounterRequest{MainDomain: "https://example.com"})
			var apiErr *APIError
			if !asAPIError(err, &apiErr) || !IsBadRequest(err) {
				t.Fatalf("ожидался *APIError 400, получено %v", err)
			}
			if apiErr.Code != tc.wantCode || apiErr.Message != tc.wantMessage {
				t.Errorf("code = %q, message = %q (%d символов), want %q, %q",
					apiErr.Code, apiErr.Message, utf8.RuneCountInString(apiErr.Message), tc.wantCode, tc.wantMessage)
			}
			if n := utf8.RuneCountInString(apiErr.Message); n > maxErrorTextRunes {
				t.Errorf("сообщение длиннее %d символов: %d", maxErrorTextRunes, n)
			}
		})
	}
}
