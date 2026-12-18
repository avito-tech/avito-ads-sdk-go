package avito

// Тесты счётчиков и целей (swagger 1.8.0) и разбора ответов списков.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

const countersPath = acct + "/pixel/counters"

// apiRequests возвращает запросы к API без запросов токена.
func apiRequests(ts *testServer) []recordedRequest {
	var out []recordedRequest
	for _, r := range ts.requests {
		if r.Path != "/token" {
			out = append(out, r)
		}
	}
	return out
}

// noContent отвечает 204 без тела.
func noContent(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Api-Point-Balance", "90")
	w.WriteHeader(http.StatusNoContent)
}

func countersJSON(n, from int) string {
	items := make([]string, n)
	for i := range items {
		items[i] = `{"id":` + strconv.Itoa(from+i) + `,"name":"c` + strconv.Itoa(from+i) + `"}`
	}
	return `{"counters":[` + strings.Join(items, ",") + `]}`
}

func goalsJSON(n, from int) string {
	items := make([]string, n)
	for i := range items {
		items[i] = `{"id":` + strconv.Itoa(from+i) + `,"counterID":7}`
	}
	return `{"goals":[` + strings.Join(items, ",") + `]}`
}

func TestCountersListParsesNullableFields(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("GET", countersPath, jsonHandler(200, `{"counters":[
		{"id":3771894,"accountID":123456789,"name":"Сайт","mainDomain":"https://example.com",
		 "domains":["example.com"],"status":"no_data","createdAt":"2026-10-02T11:21:04.16+03:00",
		 "lastEventAt":null,"favicon":null,"ecomEnabled":false,"dataLayerName":null},
		{"id":2,"accountID":123456789,"name":"Магазин","mainDomain":"https://shop.example",
		 "domains":["shop.example","m.shop.example"],"status":"paused_by_robot",
		 "createdAt":"2026-10-03T10:00:00+03:00","lastEventAt":"2026-12-17T09:00:00.5+03:00",
		 "favicon":"data:image/png;base64,AAAA","ecomEnabled":null,"dataLayerName":"myLayer"}
	]}`, map[string]string{"Api-Point-Balance": "95"}))
	c := newTestClient(t, ts)

	page, err := c.Counters.List(context.Background(), CounterListRequest{})
	if err != nil {
		t.Fatal(err)
	}
	reqs := apiRequests(ts)
	if len(reqs) != 1 || reqs[0].Method != "GET" || reqs[0].Path != countersPath {
		t.Fatalf("requests = %+v", reqs)
	}
	if reqs[0].Query != "limit=100&page=1" || reqs[0].Body != "" {
		t.Errorf("query = %q, body = %q", reqs[0].Query, reqs[0].Body)
	}
	if page.Total != 0 || page.Page != 1 || page.Limit != 100 || page.APIPointBalance != 95 || page.HasNextPage() {
		t.Errorf("page = %+v", page)
	}
	if len(page.Items) != 2 {
		t.Fatalf("items = %+v", page.Items)
	}
	a, b := page.Items[0], page.Items[1]
	if a.ID != 3771894 || a.AccountID != 123456789 || a.Name != "Сайт" || a.MainDomain != "https://example.com" ||
		len(a.Domains) != 1 || a.Status != CounterStatusNoData || a.CreatedAt != "2026-10-02T11:21:04.16+03:00" {
		t.Errorf("counter[0] = %+v", a)
	}
	if a.LastEventAt != nil || a.Favicon != nil || a.DataLayerName != nil {
		t.Errorf("null-поля должны быть nil: %+v", a)
	}
	if a.EcomEnabled == nil || *a.EcomEnabled {
		t.Errorf("ecomEnabled=false должен быть *false, получено %v", a.EcomEnabled)
	}
	if b.Status != CounterStatus("paused_by_robot") {
		t.Errorf("неизвестный статус должен сохраниться строкой, получено %q", b.Status)
	}
	if b.EcomEnabled != nil {
		t.Errorf("ecomEnabled=null должен быть nil, получено %v", *b.EcomEnabled)
	}
	if b.LastEventAt == nil || *b.LastEventAt != "2026-12-17T09:00:00.5+03:00" ||
		b.Favicon == nil || !strings.HasPrefix(*b.Favicon, "data:image/png") ||
		b.DataLayerName == nil || *b.DataLayerName != "myLayer" || len(b.Domains) != 2 {
		t.Errorf("counter[1] = %+v", b)
	}
}

func TestCountersListQuery(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("GET", countersPath, jsonHandler(200, `{"counters":[]}`, nil))
	c := newTestClient(t, ts)
	ctx := context.Background()

	cases := []struct {
		req  CounterListRequest
		want string
	}{
		{CounterListRequest{WithFavicon: true}, "limit=100&page=1&withFavicon=true"},
		{CounterListRequest{Page: 3, Limit: 200}, "limit=200&page=3"},
		{CounterListRequest{Limit: 1, WithFavicon: false}, "limit=1&page=1"},
	}
	for _, tc := range cases {
		page, err := c.Counters.List(ctx, tc.req)
		if err != nil {
			t.Fatal(err)
		}
		reqs := apiRequests(ts)
		if got := reqs[len(reqs)-1].Query; got != tc.want {
			t.Errorf("%+v: query = %q, want %q", tc.req, got, tc.want)
		}
		if len(page.Items) != 0 {
			t.Errorf("items = %+v", page.Items)
		}
	}
}

func TestCountersListValidation(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	c := newTestClient(t, ts)
	ctx := context.Background()

	for _, req := range []CounterListRequest{{Limit: 201}, {Limit: -1}, {Page: -1}} {
		if _, err := c.Counters.List(ctx, req); !errors.Is(err, ErrValidation) {
			t.Errorf("List(%+v): ожидалась ErrValidation, получено %v", req, err)
		}
		if err := c.Counters.Iterate(ctx, req, func(Counter) bool { return true }); !errors.Is(err, ErrValidation) {
			t.Errorf("Iterate(%+v): ожидалась ErrValidation, получено %v", req, err)
		}
	}
	for _, req := range []GoalListRequest{{Limit: 201}, {Limit: -5}, {Page: -1}} {
		if _, err := c.Counters.ListGoals(ctx, 7, req); !errors.Is(err, ErrValidation) {
			t.Errorf("ListGoals(%+v): ожидалась ErrValidation, получено %v", req, err)
		}
		if err := c.Counters.IterateGoals(ctx, 7, req, func(CounterGoal) bool { return true }); !errors.Is(err, ErrValidation) {
			t.Errorf("IterateGoals(%+v): ожидалась ErrValidation, получено %v", req, err)
		}
	}
	if len(ts.requests) != 0 {
		t.Errorf("при ошибке валидации запросов быть не должно: %+v", ts.requests)
	}
}

func TestCountersIterateStopsOnPartialPage(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.enqueue("GET", countersPath, jsonHandler(200, countersJSON(200, 1), nil))
	ts.enqueue("GET", countersPath, jsonHandler(200, countersJSON(200, 201), nil))
	ts.enqueue("GET", countersPath, jsonHandler(200, countersJSON(3, 401), nil))
	c := newTestClient(t, ts)

	var ids []int64
	err := c.Counters.Iterate(context.Background(), CounterListRequest{WithFavicon: true}, func(cn Counter) bool {
		ids = append(ids, cn.ID)
		return true
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 403 || ids[0] != 1 || ids[402] != 403 {
		t.Errorf("получено %d счётчиков: первый %v", len(ids), ids[:1])
	}
	reqs := apiRequests(ts)
	want := []string{
		"limit=200&page=1&withFavicon=true",
		"limit=200&page=2&withFavicon=true",
		"limit=200&page=3&withFavicon=true",
	}
	if len(reqs) != len(want) {
		t.Fatalf("ожидалось %d запросов, получено %d", len(want), len(reqs))
	}
	for i, r := range reqs {
		if r.Query != want[i] {
			t.Errorf("запрос %d: query = %q, want %q", i+1, r.Query, want[i])
		}
	}
}

func TestCountersIterateEmptyLastPageAndEarlyStop(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.enqueue("GET", countersPath, jsonHandler(200, countersJSON(2, 1), nil))
	ts.enqueue("GET", countersPath, jsonHandler(200, `{"counters":[]}`, nil))
	c := newTestClient(t, ts)
	ctx := context.Background()

	// Полная страница из 2 и пустая следующая — обход заканчивается.
	n := 0
	if err := c.Counters.Iterate(ctx, CounterListRequest{Limit: 2}, func(Counter) bool { n++; return true }); err != nil {
		t.Fatal(err)
	}
	if n != 2 || len(apiRequests(ts)) != 2 {
		t.Errorf("n = %d, запросов %d", n, len(apiRequests(ts)))
	}

	// yield == false останавливает обход без следующего запроса.
	ts.enqueue("GET", countersPath, jsonHandler(200, countersJSON(2, 1), nil))
	before := len(apiRequests(ts))
	n = 0
	if err := c.Counters.Iterate(ctx, CounterListRequest{Limit: 2, Page: 5}, func(Counter) bool { n++; return false }); err != nil {
		t.Fatal(err)
	}
	reqs := apiRequests(ts)
	if n != 1 || len(reqs) != before+1 || reqs[len(reqs)-1].Query != "limit=2&page=5" {
		t.Errorf("n = %d, запросы = %+v", n, reqs[before:])
	}
}

func TestCountersCreate(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("POST", countersPath, jsonHandler(200, `{"createdID":4242}`, nil))
	c := newTestClient(t, ts)
	ctx := context.Background()

	id, err := c.Counters.Create(ctx, CreateCounterRequest{MainDomain: "https://example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if id != 4242 {
		t.Errorf("id = %d", id)
	}
	if _, err := c.Counters.Create(ctx, CreateCounterRequest{MainDomain: "https://example.com", Name: Ptr("SDK 1.8.0 check")}); err != nil {
		t.Fatal(err)
	}
	reqs := apiRequests(ts)
	want := []string{
		`{"mainDomain":"https://example.com"}`,
		`{"mainDomain":"https://example.com","name":"SDK 1.8.0 check"}`,
	}
	for i, r := range reqs {
		if r.Method != "POST" || r.Path != countersPath || r.Body != want[i] {
			t.Errorf("запрос %d: %s %s %s, want body %s", i+1, r.Method, r.Path, r.Body, want[i])
		}
	}

	for _, domain := range []string{"", "  "} {
		if _, err := c.Counters.Create(ctx, CreateCounterRequest{MainDomain: domain}); !errors.Is(err, ErrValidation) {
			t.Errorf("mainDomain=%q: ожидалась ErrValidation, получено %v", domain, err)
		}
	}
	if len(apiRequests(ts)) != 2 {
		t.Errorf("при ошибке валидации запроса быть не должно")
	}
}

func TestCountersUpdateSendsOnlySetFields(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("PATCH", countersPath+"/3771894", noContent)
	c := newTestClient(t, ts)
	ctx := context.Background()

	cases := []struct {
		req  UpdateCounterRequest
		want string
	}{
		{UpdateCounterRequest{Name: Ptr("Новое имя")}, `{"name":"Новое имя"}`},
		{UpdateCounterRequest{EcomEnabled: Ptr(false)}, `{"ecomEnabled":false}`},
		{UpdateCounterRequest{DataLayerName: Ptr("dl"), EcomEnabled: Ptr(true)}, `{"ecomEnabled":true,"dataLayerName":"dl"}`},
	}
	for _, tc := range cases {
		if err := c.Counters.Update(ctx, 3771894, tc.req); err != nil {
			t.Fatalf("%s: %v", tc.want, err)
		}
		reqs := apiRequests(ts)
		last := reqs[len(reqs)-1]
		if last.Method != "PATCH" || last.Path != countersPath+"/3771894" || last.Body != tc.want {
			t.Errorf("%s %s %s, want body %s", last.Method, last.Path, last.Body, tc.want)
		}
	}

	if err := c.Counters.Update(ctx, 3771894, UpdateCounterRequest{}); !errors.Is(err, ErrValidation) {
		t.Errorf("пустой запрос: ожидалась ErrValidation, получено %v", err)
	}
	if len(apiRequests(ts)) != len(cases) {
		t.Errorf("при ошибке валидации запроса быть не должно")
	}
}

func TestCountersUpdateErrors(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("PATCH", countersPath+"/1", jsonHandler(404, `{"code":"404","message":"counter not found"}`, nil))
	ts.on("PATCH", countersPath+"/2/goals/3", jsonHandler(400, `{"code":"400","message":"bad request"}`, nil))
	c := newTestClient(t, ts)
	ctx := context.Background()

	if err := c.Counters.Update(ctx, 1, UpdateCounterRequest{Name: Ptr("x")}); !IsNotFound(err) {
		t.Errorf("ожидалась 404, получено %v", err)
	}
	if err := c.Counters.UpdateGoal(ctx, 2, 3, UpdateGoalRequest{Name: Ptr("x")}); !IsBadRequest(err) {
		t.Errorf("ожидалась 400, получено %v", err)
	}
}

func TestCountersListGoalsParsesConditions(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	goalsPath := countersPath + "/3771894/goals"
	ts.on("GET", goalsPath, jsonHandler(200, `{"goals":[
		{"id":1,"counterID":3771894,"name":"Визит","targetType":"visit","status":"no_data","lastEventAt":null,
		 "occurrenceCondition":{"occurrenceType":"visit","watchPageUrl":null,"goalName":null,"ecomEventName":null}},
		{"id":2,"counterID":3771894,"name":"Спасибо","targetType":"purchase","status":"active",
		 "lastEventAt":"2026-12-17T10:00:00+03:00",
		 "occurrenceCondition":{"occurrenceType":"pageView","watchPageUrl":"https://example.com/thanks*","goalName":null}},
		{"id":3,"counterID":3771894,"name":"Корзина","targetType":"unknown","status":"archived","lastEventAt":null,
		 "occurrenceCondition":{"occurrenceType":"ecom","ecomEventName":"add_to_cart"}},
		{"id":4,"counterID":3771894,"name":"Без условия","targetType":"lead_v2","status":"no_data","lastEventAt":null,
		 "occurrenceCondition":null},
		{"id":5,"counterID":3771894,"name":"JS","targetType":"contact","status":"no_data","lastEventAt":null,
		 "occurrenceCondition":{"occurrenceType":"scroll_depth","goalName":""}}
	]}`, nil))
	c := newTestClient(t, ts)

	page, err := c.Counters.ListGoals(context.Background(), 3771894, GoalListRequest{Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	reqs := apiRequests(ts)
	if len(reqs) != 1 || reqs[0].Method != "GET" || reqs[0].Path != goalsPath || reqs[0].Query != "limit=5&page=1" {
		t.Fatalf("requests = %+v", reqs)
	}
	if page.Total != 0 || !page.HasNextPage() || len(page.Items) != 5 {
		t.Fatalf("page = %+v", page)
	}
	g := page.Items
	if g[0].ID != 1 || g[0].CounterID != 3771894 || g[0].TargetType != CounterGoalTargetTypeVisit ||
		g[0].Status != CounterGoalStatusNoData || g[0].LastEventAt != nil {
		t.Errorf("goal[0] = %+v", g[0])
	}
	if cond := g[0].OccurrenceCondition; cond == nil || cond.OccurrenceType == nil ||
		*cond.OccurrenceType != CounterGoalOccurrenceTypeVisit ||
		cond.WatchPageURL != nil || cond.GoalName != nil || cond.EcomEventName != nil {
		t.Errorf("goal[0].condition = %+v", g[0].OccurrenceCondition)
	}
	if cond := g[1].OccurrenceCondition; cond == nil || *cond.OccurrenceType != CounterGoalOccurrenceTypePageView ||
		cond.WatchPageURL == nil || *cond.WatchPageURL != "https://example.com/thanks*" || cond.GoalName != nil ||
		g[1].LastEventAt == nil || g[1].Status != CounterGoalStatusActive {
		t.Errorf("goal[1] = %+v", g[1])
	}
	if cond := g[2].OccurrenceCondition; g[2].TargetType != "unknown" || g[2].Status != "archived" || cond == nil ||
		*cond.OccurrenceType != CounterGoalOccurrenceTypeEcom || cond.EcomEventName == nil || *cond.EcomEventName != "add_to_cart" {
		t.Errorf("goal[2] = %+v", g[2])
	}
	if g[3].OccurrenceCondition != nil || g[3].TargetType != CounterGoalTargetType("lead_v2") {
		t.Errorf("goal[3] = %+v", g[3])
	}
	if cond := g[4].OccurrenceCondition; cond == nil || *cond.OccurrenceType != CounterGoalOccurrenceType("scroll_depth") ||
		cond.GoalName == nil || *cond.GoalName != "" {
		t.Errorf("пустая строка и null должны различаться: %+v", g[4].OccurrenceCondition)
	}
}

func TestCountersIterateGoals(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	goalsPath := countersPath + "/7/goals"
	ts.enqueue("GET", goalsPath, jsonHandler(200, goalsJSON(200, 1), nil))
	ts.enqueue("GET", goalsPath, jsonHandler(200, goalsJSON(1, 201), nil))
	c := newTestClient(t, ts)

	n := 0
	if err := c.Counters.IterateGoals(context.Background(), 7, GoalListRequest{}, func(CounterGoal) bool { n++; return true }); err != nil {
		t.Fatal(err)
	}
	reqs := apiRequests(ts)
	if n != 201 || len(reqs) != 2 || reqs[0].Query != "limit=200&page=1" || reqs[1].Query != "limit=200&page=2" {
		t.Errorf("n = %d, запросы = %+v", n, reqs)
	}
}

func TestCountersCreateGoal(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	goalsPath := countersPath + "/3771894/goals"
	ts.on("POST", goalsPath, jsonHandler(200, `{"createdID":99}`, map[string]string{"Api-Point-Balance": "80"}))
	c := newTestClient(t, ts)
	ctx := context.Background()

	cases := []struct {
		req  CreateGoalRequest
		want string
	}{
		{
			CreateGoalRequest{Name: "Спасибо", TargetType: CounterGoalTargetTypePurchase, OccurrenceCondition: PageViewCondition("https://example.com/thanks*")},
			`{"name":"Спасибо","targetType":"purchase","occurrenceCondition":{"occurrenceType":"pageView","watchPageUrl":"https://example.com/thanks*"}}`,
		},
		{
			CreateGoalRequest{Name: "sdk_go", TargetType: CounterGoalTargetTypeApplicationFillingOut, OccurrenceCondition: JSEventCondition("sdk_go")},
			`{"name":"sdk_go","targetType":"application_filling_out","occurrenceCondition":{"occurrenceType":"jsGoal","goalName":"sdk_go"}}`,
		},
		{
			CreateGoalRequest{Name: "Визит", TargetType: CounterGoalTargetTypeVisit, OccurrenceCondition: VisitCondition()},
			`{"name":"Визит","targetType":"visit","occurrenceCondition":{"occurrenceType":"visit"}}`,
		},
		{
			// Условие вручную, без occurrenceType, и тип цели строкой.
			CreateGoalRequest{Name: "Сырое", TargetType: "new_type", OccurrenceCondition: CounterGoalCondition{WatchPageURL: Ptr("/cart")}},
			`{"name":"Сырое","targetType":"new_type","occurrenceCondition":{"watchPageUrl":"/cart"}}`,
		},
	}
	for _, tc := range cases {
		id, err := c.Counters.CreateGoal(ctx, 3771894, tc.req)
		if err != nil {
			t.Fatalf("%s: %v", tc.want, err)
		}
		if id != 99 {
			t.Errorf("id = %d", id)
		}
		reqs := apiRequests(ts)
		last := reqs[len(reqs)-1]
		if last.Method != "POST" || last.Path != goalsPath || last.Body != tc.want {
			t.Errorf("%s %s\n body %s\n want %s", last.Method, last.Path, last.Body, tc.want)
		}
	}

	invalid := []CreateGoalRequest{
		{TargetType: CounterGoalTargetTypePurchase, OccurrenceCondition: VisitCondition()},
		{Name: " ", TargetType: CounterGoalTargetTypePurchase, OccurrenceCondition: VisitCondition()},
		{Name: "x", OccurrenceCondition: VisitCondition()},
		{Name: "x", TargetType: CounterGoalTargetTypePurchase},
	}
	for _, req := range invalid {
		if _, err := c.Counters.CreateGoal(ctx, 3771894, req); !errors.Is(err, ErrValidation) {
			t.Errorf("%+v: ожидалась ErrValidation, получено %v", req, err)
		}
	}
	if len(apiRequests(ts)) != len(cases) {
		t.Errorf("при ошибке валидации запроса быть не должно")
	}
}

func TestCountersUpdateGoal(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	goalPath := countersPath + "/3771894/goals/55"
	ts.on("PATCH", goalPath, noContent)
	c := newTestClient(t, ts)
	ctx := context.Background()

	cases := []struct {
		req  UpdateGoalRequest
		want string
	}{
		{UpdateGoalRequest{Name: Ptr("sdk_go renamed")}, `{"name":"sdk_go renamed"}`},
		{UpdateGoalRequest{TargetType: Ptr(CounterGoalTargetTypeContact)}, `{"targetType":"contact"}`},
		{UpdateGoalRequest{Name: Ptr(""), TargetType: Ptr(CounterGoalTargetType("future"))}, `{"name":"","targetType":"future"}`},
	}
	for _, tc := range cases {
		if err := c.Counters.UpdateGoal(ctx, 3771894, 55, tc.req); err != nil {
			t.Fatalf("%s: %v", tc.want, err)
		}
		reqs := apiRequests(ts)
		last := reqs[len(reqs)-1]
		if last.Method != "PATCH" || last.Path != goalPath || last.Body != tc.want {
			t.Errorf("%s %s %s, want body %s", last.Method, last.Path, last.Body, tc.want)
		}
	}
	if err := c.Counters.UpdateGoal(ctx, 3771894, 55, UpdateGoalRequest{}); !errors.Is(err, ErrValidation) {
		t.Errorf("пустой запрос: ожидалась ErrValidation, получено %v", err)
	}
	if len(apiRequests(ts)) != len(cases) {
		t.Errorf("при ошибке валидации запроса быть не должно")
	}
}

func TestTransportPatchNoContent(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("PATCH", acct+"/x", noContent)
	c := newTestClient(t, ts)

	var out map[string]any
	balance, err := c.tr.do(context.Background(), "PATCH", "v1/account/123456789/x", map[string]any{"a": 1}, &out)
	if err != nil {
		t.Fatal(err)
	}
	if balance != 90 || out != nil {
		t.Errorf("balance = %d, out = %v", balance, out)
	}
	last := apiRequests(ts)[0]
	if last.Method != "PATCH" || last.Body != `{"a":1}` {
		t.Errorf("request = %+v", last)
	}
}

func TestListsReturnDecodeErrorOnBrokenResponse(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.enqueue("POST", acct+"/campaigns", jsonHandler(200, `{"total":"много","campaigns":[]}`, nil))
	ts.enqueue("POST", acct+"/campaigns", jsonHandler(200, `{"total":1,"campaigns":{"id":1}}`, nil))
	ts.enqueue("POST", acct+"/campaigns", jsonHandler(200, `{"total":1,"campaigns":[{"id":"один"}]}`, nil))
	ts.on("GET", countersPath, jsonHandler(200, `{"counters":[{"id":1,"domains":"example.com"}]}`, nil))
	ts.on("GET", countersPath+"/7/goals", jsonHandler(200, `{"goals":"нет"}`, nil))
	c := newTestClient(t, ts)
	ctx := context.Background()

	check := func(name string, err error) {
		t.Helper()
		if err == nil {
			t.Errorf("%s: ожидалась ошибка разбора ответа", name)
			return
		}
		var apiErr *APIError
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &apiErr) || errors.Is(err, ErrValidation) || !errors.As(err, &typeErr) ||
			!strings.Contains(err.Error(), "не удалось разобрать ответ") {
			t.Errorf("%s: неожиданная ошибка %v", name, err)
		}
	}
	for i := 0; i < 3; i++ {
		page, err := c.Campaigns.List(ctx, ListRequest{})
		check("campaigns", err)
		if page.Items != nil || page.Total != 0 {
			t.Errorf("при ошибке страница должна быть пустой: %+v", page)
		}
	}
	_, err := c.Counters.List(ctx, CounterListRequest{})
	check("counters", err)
	_, err = c.Counters.ListGoals(ctx, 7, GoalListRequest{})
	check("goals", err)
	err = c.Counters.Iterate(ctx, CounterListRequest{}, func(Counter) bool { return true })
	check("iterate counters", err)
}

func TestPaginatedResultHasNextPageWithoutTotal(t *testing.T) {
	full := PaginatedResult[int]{Items: []int{1, 2}, Page: 1, Limit: 2, totalUnknown: true}
	partial := PaginatedResult[int]{Items: []int{1}, Page: 1, Limit: 2, totalUnknown: true}
	if !full.HasNextPage() || partial.HasNextPage() {
		t.Error("без total следующая страница есть, только если текущая заполнена целиком")
	}
}

func TestContractBuilderExternalForbiddenFields(t *testing.T) {
	external := func() *ContractBuilder {
		return ExternalContract("EXT-1").Advertiser(1).
			CounterpartyType(CounterpartyAdvertiserIntermediary).
			Intermediary(map[string]any{"inn": "1"})
	}
	if _, err := external().Date("2025-01-01").Build(); err != nil {
		t.Fatalf("external без subject и object должен быть валиден: %v", err)
	}
	cases := map[string]*ContractBuilder{
		"subject": external().Subject(ContractSubjectDistribution),
		"object":  external().Object(ContractActionCommercial),
		"number":  external().Number("A-1"),
	}
	for field, b := range cases {
		_, err := b.Build()
		if !errors.Is(err, ErrValidation) || !strings.Contains(err.Error(), "нельзя передавать "+field) {
			t.Errorf("external + %s: ожидалась ErrValidation с именем поля, получено %v", field, err)
		}
	}
	// intermediary без object — в тексте ошибки все обязательные поля типа.
	_, err := IntermediaryContract().Advertiser(1).CounterpartyType(CounterpartyDirectWithAdvertiser).
		Subject(ContractSubjectMediation).Date("2025-01-01").
		Intermediary(map[string]any{"inn": "1"}).Build()
	if !errors.Is(err, ErrValidation) || !strings.Contains(err.Error(), "обязательны subject, object, date") {
		t.Errorf("intermediary без object: %v", err)
	}
	// intermediary без number валиден.
	if _, err := IntermediaryContract().Advertiser(1).CounterpartyType(CounterpartyDirectWithAdvertiser).
		Subject(ContractSubjectMediation).Object(ContractActionCommercial).Date("2025-01-01").
		Intermediary(map[string]any{"inn": "1"}).Build(); err != nil {
		t.Errorf("intermediary без number должен быть валиден: %v", err)
	}
}
