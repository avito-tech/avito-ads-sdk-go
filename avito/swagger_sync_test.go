package avito

// Тесты синхронизации со swagger (1.4.0 и новее): новые поля, nullable-бюджет,
// политика неизвестных значений enum, 409, 207, User-Agent, версия, дерево аккаунта.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestVersionMatchesOpenAPI(t *testing.T) {
	raw, err := os.ReadFile("../openapi.json")
	if err != nil {
		t.Fatalf("openapi.json: %v", err)
	}
	var spec struct {
		Info struct {
			Version string `json:"version"`
		} `json:"info"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("openapi.json: %v", err)
	}
	if spec.Info.Version != APIVersion || Version != APIVersion {
		t.Errorf("версии расходятся: openapi.json=%q APIVersion=%q Version=%q",
			spec.Info.Version, APIVersion, Version)
	}
}

func TestBuildUserAgent(t *testing.T) {
	sdk := "avito-ads-sdk-go/" + Version
	cases := []struct{ custom, want string }{
		{"", sdk},
		{"  ", sdk},
		{"my-app/1.0", "my-app/1.0 " + sdk},
		{"my-app/1.0 avito-ads-sdk-go/1.4.0", "my-app/1.0 avito-ads-sdk-go/1.4.0"},
		{"My-App AVITO-ADS-SDK-GO/9.9.9", "My-App AVITO-ADS-SDK-GO/9.9.9"},
	}
	for _, tc := range cases {
		if got := buildUserAgent(tc.custom); got != tc.want {
			t.Errorf("buildUserAgent(%q) = %q, want %q", tc.custom, got, tc.want)
		}
	}
}

func TestUserAgentSentInTokenAndAPIRequests(t *testing.T) {
	cases := []struct {
		name string
		opts []Option
		want string
	}{
		{"default", nil, "avito-ads-sdk-go/" + Version},
		{"custom", []Option{WithUserAgent("my-app/1.0")}, "my-app/1.0 avito-ads-sdk-go/" + Version},
		{"no-duplicate", []Option{WithUserAgent("my-app/1.0 avito-ads-sdk-go/" + Version)}, "my-app/1.0 avito-ads-sdk-go/" + Version},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ts := newTestServer()
			defer ts.close()
			ts.on("POST", "/token", tokenHandler("t"))
			ts.on("GET", balancePath, jsonHandler(200, map[string]any{"balance": 1}, nil))
			opts := append([]Option{
				WithHTTPClient(&http.Client{Transport: &rewriteTransport{target: ts.srv.URL}}),
				WithRetryBaseWait(0),
			}, tc.opts...)
			c, err := NewClient("cid", "secret", 123456789, opts...)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := c.Account.GetBalance(context.Background()); err != nil {
				t.Fatal(err)
			}
			if len(ts.requests) != 2 {
				t.Fatalf("ожидалось 2 запроса (токен и баланс), получено %d", len(ts.requests))
			}
			for _, r := range ts.requests {
				if r.UA != tc.want {
					t.Errorf("%s %s: User-Agent = %q, want %q", r.Method, r.Path, r.UA, tc.want)
				}
			}
		})
	}
}

func TestBalanceKopeks(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("GET", balancePath, jsonHandler(200, map[string]any{
		"balance": 150, "balanceKopeks": 15050, "bonusBalance": 5, "bonusBalanceKopeks": 501,
	}, nil))
	c := newTestClient(t, ts)
	b, err := c.Account.GetBalance(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if b.BalanceKopeks != 15050 || b.BonusBalanceKopeks != 501 {
		t.Errorf("balance = %+v", b)
	}
}

func TestCampaignBudgetNullable(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("POST", acct+"/campaigns", jsonHandler(200, `{"total":3,"campaigns":[
		{"id":1,"budget":1000,"budgetKopeks":100050,"budgetFrequency":"daily","statusReasons":[],"topStatusReason":""},
		{"id":2,"budgetFrequency":"mixed","statusReasons":[],"topStatusReason":""},
		{"id":3,"budget":0,"budgetKopeks":null,"budgetFrequency":"entirePeriod","performanceAdditionalAgreementID":77,"statusReasons":[],"topStatusReason":""}
	]}`, nil))
	c := newTestClient(t, ts)
	page, err := c.Campaigns.List(context.Background(), ListRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 3 {
		t.Fatalf("items = %d", len(page.Items))
	}
	daily, mixed, empty := page.Items[0], page.Items[1], page.Items[2]
	if daily.Budget == nil || *daily.Budget != 1000 || daily.BudgetKopeks == nil || *daily.BudgetKopeks != 100050 {
		t.Errorf("daily: budget=%v budgetKopeks=%v", daily.Budget, daily.BudgetKopeks)
	}
	if daily.BudgetFrequency != CampaignBudgetFrequencyDaily {
		t.Errorf("daily: budgetFrequency=%q", daily.BudgetFrequency)
	}
	if mixed.Budget != nil || mixed.BudgetKopeks != nil || mixed.BudgetFrequency != CampaignBudgetFrequencyMixed {
		t.Errorf("mixed: отсутствующий бюджет должен быть nil: %+v", mixed)
	}
	if empty.Budget == nil || *empty.Budget != 0 || empty.BudgetKopeks != nil {
		t.Errorf("empty: budget=%v budgetKopeks=%v", empty.Budget, empty.BudgetKopeks)
	}
	if mixed.PerformanceAdditionalAgreementID != nil ||
		empty.PerformanceAdditionalAgreementID == nil || *empty.PerformanceAdditionalAgreementID != 77 {
		t.Errorf("performanceAdditionalAgreementID разобран неверно")
	}
}

// Политика неизвестных значений: значения, которых нет в SDK, сохраняются как есть.
func TestUnknownEnumValuesAreTolerated(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("POST", acct+"/campaigns", jsonHandler(200, `{"total":1,"campaigns":[
		{"id":1,"status":"some_future_status","budgetFrequency":"weekly_new","statusReasons":["manual","brand_new_reason"],"topStatusReason":"brand_new_reason"}
	]}`, nil))
	ts.on("POST", acct+"/groups", jsonHandler(200, `{"total":1,"groups":[
		{"id":2,"status":"some_future_status","budgetFrequency":"hourly","format":"newFormat","pace":"turbo",
		 "frequencyRules":[{"count":3,"period":"quarter"}],"statusReasons":["brand_new_reason"],"topStatusReason":""}
	]}`, nil))
	ts.on("POST", acct+"/creatives", jsonHandler(200, `{"total":1,"creatives":[
		{"id":3,"status":"some_future_status","statusReasons":["brand_new_reason"],"topStatusReason":"brand_new_reason"}
	]}`, nil))
	c := newTestClient(t, ts)
	ctx := context.Background()

	cp, err := c.Campaigns.List(ctx, ListRequest{})
	if err != nil {
		t.Fatalf("campaigns: %v", err)
	}
	cm := cp.Items[0]
	if cm.Status != "some_future_status" || cm.BudgetFrequency != "weekly_new" ||
		strings.Join(cm.StatusReasons, ",") != "manual,brand_new_reason" || cm.TopStatusReason != "brand_new_reason" {
		t.Errorf("campaign = %+v", cm)
	}

	gp, err := c.Groups.List(ctx, ListRequest{})
	if err != nil {
		t.Fatalf("groups: %v", err)
	}
	g := gp.Items[0]
	if g.Status != "some_future_status" || g.BudgetFrequency != "hourly" || g.Format != "newFormat" ||
		g.Pace != "turbo" || len(g.FrequencyRules) != 1 || g.FrequencyRules[0].Period != "quarter" ||
		len(g.StatusReasons) != 1 || g.TopStatusReason != "" {
		t.Errorf("group = %+v", g)
	}

	crp, err := c.Creatives.List(ctx, ListRequest{})
	if err != nil {
		t.Fatalf("creatives: %v", err)
	}
	cr := crp.Items[0]
	if cr.Status != "some_future_status" || cr.TopStatusReason != "brand_new_reason" || len(cr.StatusReasons) != 1 {
		t.Errorf("creative = %+v", cr)
	}
}

func TestGroupNewFields(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("POST", acct+"/groups", jsonHandler(200, `{"total":1,"groups":[{
		"id":5,"status":"will_launch_soon","budget":100,"budgetKopeks":10000,"price":25,"priceKopeks":2550,
		"budgetFrequency":"entirePeriod","frequencyRules":[{"count":3,"period":"day"},{"count":10,"period":"week"}],
		"frequencyCount":3,"frequencyPeriod":"day","startASAP":true,"priceControl":"manual","pace":"even",
		"format":"native","audienceType":"autotargeting","scheduleType":"custom",
		"activitySchedule":{"monday":[9,10,11],"sunday":[]},"actions":["pause"],"userID":42,
		"periodStartAt":"2026-11-01T00:00:00Z","periodEndAt":null,"periodTimezone":"Europe/Moscow",
		"targetingLocationIDs":[637640],"targetingInterestIDs":["auto"],
		"statusReasons":["scheduled_start"],"topStatusReason":"scheduled_start"
	}]}`, nil))
	c := newTestClient(t, ts)
	page, err := c.Groups.List(context.Background(), ListRequest{})
	if err != nil {
		t.Fatal(err)
	}
	g := page.Items[0]
	if g.BudgetKopeks != 10000 || g.PriceKopeks != 2550 || g.BudgetFrequency != BudgetFrequencyEntirePeriod {
		t.Errorf("деньги/периодичность: %+v", g)
	}
	if len(g.FrequencyRules) != 2 || g.FrequencyRules[1] != (FrequencyRule{Count: 10, Period: FrequencyPeriodWeek}) {
		t.Errorf("frequencyRules = %+v", g.FrequencyRules)
	}
	if g.FrequencyCount != 3 || g.FrequencyPeriod != FrequencyPeriodDay {
		t.Errorf("frequencyCount/Period = %d/%q", g.FrequencyCount, g.FrequencyPeriod)
	}
	if !g.StartASAP || g.PriceControl != GroupPriceControlManual || g.Pace != PaceEven ||
		g.Format != GroupFormatNative || g.AudienceType != AudienceTypeAutotargeting ||
		g.ScheduleType != ScheduleTypeCustom || g.UserID != 42 || g.PeriodEndAt != "" ||
		g.PeriodTimezone != "Europe/Moscow" || g.Status != GroupStatusWillLaunchSoon {
		t.Errorf("group = %+v", g)
	}
	if g.ActivitySchedule == nil || len(g.ActivitySchedule.Monday) != 3 || g.ActivitySchedule.Tuesday != nil {
		t.Errorf("activitySchedule = %+v", g.ActivitySchedule)
	}
	if len(g.TargetingLocationIDs) != 1 || g.TargetingInterestIDs[0] != "auto" || g.Actions[0] != "pause" {
		t.Errorf("targeting/actions = %+v", g)
	}
}

func TestCreativeAndContractNewFields(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("POST", acct+"/creatives", jsonHandler(200, `{"total":1,"creatives":[{
		"id":7,"status":"unpausing","kktuFields":[{"key":"kktu","value":"30.10.1"}],
		"landingID":null,"originUrl":"https://example.com/?a=1","previewUrl":"https://p","userID":9,
		"statusReasons":[],"topStatusReason":""
	}]}`, nil))
	ts.on("POST", acct+"/contracts", jsonHandler(200, `{"total":1,"contracts":[{
		"id":1,"accountID":2,"type":"service","isAgentActingForPublisher":true,"isCreativeReporter":null
	}]}`, nil))
	c := newTestClient(t, ts)
	ctx := context.Background()
	cp, err := c.Creatives.List(ctx, ListRequest{})
	if err != nil {
		t.Fatal(err)
	}
	cr := cp.Items[0]
	if cr.Status != CreativeStatusUnpausing || len(cr.KKTUFields) != 1 || cr.KKTUFields[0].Value != "30.10.1" ||
		cr.LandingID != nil || cr.OriginURL == "" || cr.PreviewURL != "https://p" || cr.UserID != 9 ||
		cr.StatusReasons == nil {
		t.Errorf("creative = %+v", cr)
	}
	kp, err := c.Contracts.List(ctx, ListRequest{})
	if err != nil {
		t.Fatal(err)
	}
	k := kp.Items[0]
	if k.IsAgentActingForPublisher == nil || !*k.IsAgentActingForPublisher || k.IsCreativeReporter != nil {
		t.Errorf("contract = %+v", k)
	}
}

func TestChangeBudgetAndPriceConflict(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	conflict := jsonHandler(409, map[string]any{"code": "conflict", "message": "группа с автоставкой"}, nil)
	ts.on("POST", acct+"/group/10/change-budget", conflict)
	ts.on("POST", acct+"/group/10/change-price", conflict)
	c := newTestClient(t, ts)
	ctx := context.Background()
	for name, err := range map[string]error{
		"change-budget": c.Groups.ChangeBudget(ctx, 10, 100),
		"change-price":  c.Groups.ChangePrice(ctx, 10, 25),
	} {
		if !IsConflict(err) {
			t.Errorf("%s: ожидался IsConflict, получено %v", name, err)
		}
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != 409 || apiErr.Code != "conflict" {
			t.Errorf("%s: ошибка должна оставаться *APIError: %v", name, err)
		}
		if IsBadRequest(err) || IsNotFound(err) {
			t.Errorf("%s: 409 не должна классифицироваться как 400/404", name)
		}
	}
	if IsConflict(errors.New("x")) || IsConflict(nil) {
		t.Error("IsConflict для не-API ошибки должен быть false")
	}
}

func sandboxInput() SandboxAccountInput {
	return SandboxAccountInput{
		INN: "7712345678", ShortName: "Тест", LongName: "ООО «Тест»", OGRN: "1177746123456",
		LegalAddress: "Москва", LegalType: LegalTypeUL,
		Contact: map[string]any{"name": "Иван", "phone": "+79990000000"},
	}
}

func TestSandboxAccount207WithWarnings(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("POST", acct, jsonHandler(207, map[string]any{
		"accountID": 555, "warnings": []string{"не удалось пополнить баланс"},
	}, nil))
	c := newTestClient(t, ts)
	out, err := c.Account.CreateSandboxAccount(context.Background(), sandboxInput())
	if err != nil {
		t.Fatalf("207 должен считаться успехом: %v", err)
	}
	if out.AccountID != 555 || len(out.Warnings) != 1 {
		t.Errorf("out = %+v", out)
	}
	body := ts.requests[len(ts.requests)-1].Body
	if !strings.Contains(body, `"legalType":"ul"`) || strings.Contains(body, "actualAddress") {
		t.Errorf("тело запроса: legalType обязателен, пустой actualAddress не отправляется: %s", body)
	}
}

func TestSandboxAccountRequiresLegalType(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	c := newTestClient(t, ts)
	in := sandboxInput()
	in.LegalType = ""
	if _, err := c.Account.CreateSandboxAccount(context.Background(), in); !errors.Is(err, ErrValidation) {
		t.Errorf("без legalType ожидалась ErrValidation, получено %v", err)
	}
}

func TestAccountGetSingleRequest(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.enqueue("GET", acct, jsonHandler(200, map[string]any{"account": map[string]any{"inn": "7712345678"}}, nil))
	ts.enqueue("GET", acct, jsonHandler(200, map[string]any{"account": nil}, nil))
	c := newTestClient(t, ts)
	ctx := context.Background()

	acc, err := c.Account.Get(ctx)
	if err != nil || acc.INN != "7712345678" {
		t.Fatalf("acc=%v err=%v", acc, err)
	}
	if _, err := c.Account.Get(ctx); err == nil {
		t.Error("ответ без account должен давать ошибку")
	}
	gets := 0
	for _, r := range ts.requests {
		if r.Method == "GET" && r.Path == acct {
			gets++
		}
	}
	if gets != 2 {
		t.Errorf("Get должен делать один запрос на вызов, всего запросов %d", gets)
	}
}

func TestStatisticsKopeksAndCampaignStatistic(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("POST", acct+"/campaigns/555/stats", jsonHandler(200, `{
		"campaign":{"id":555,"name":"К","paymentModel":"CPC","campaignType":"textImage","data":[],
			"totalData":{"views":10,"clicks":1,"ctr":0.1,"spend":12,"spendBonus":0,"spendKopeks":1234,"spendBonusKopeks":5,"cpm":1,"cpc":1}},
		"groups":[{"id":1,"name":"Г","data":[],"totalData":{"spend":1,"spendKopeks":150}}],
		"creatives":[{"id":2,"groupId":1,"name":"Кр","data":[],"totalData":{}}]
	}`, nil))
	c := newTestClient(t, ts)
	st, err := c.Statistics.Campaign(context.Background(), 555, "2026-11-01", "2026-11-10")
	if err != nil {
		t.Fatal(err)
	}
	if st.Campaign.PaymentModel != PaymentModelCPC || st.Campaign.TotalData.SpendKopeks != 1234 ||
		st.Campaign.TotalData.SpendBonusKopeks != 5 || st.Groups[0].TotalData.SpendKopeks != 150 ||
		st.Creatives[0].GroupID != 1 {
		t.Errorf("stats = %+v", st)
	}
}

// --- swagger 1.5.1: конверсии и лимит ID в статистике ---

func TestStatisticsConversionsClickIn(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("POST", acct+"/campaigns/555/stats", jsonHandler(200, `{
		"campaign":{"id":555,"data":[{"timestamp":"2026-11-01T00:00:00Z","conversions":{
			"contacts":{"totalCount":5,"webCount":2,"mavCount":1,"androidCount":1,"iosCount":1,"cr":0.05},
			"subscriptions":{"totalCount":0,"webCount":0,"mavCount":0,"androidCount":0,"iosCount":0,"cr":0},
			"cpaKopeks":0,"goalType":"contacts","cr":0.05}}],
			"totalData":{"conversions":null}},
		"groups":[],
		"creatives":[{"id":2,"groupId":1,"data":[],"totalData":{}}]
	}`, nil))
	c := newTestClient(t, ts)
	st, err := c.Statistics.Campaign(context.Background(), 555, "2026-11-01", "2026-11-10", WithConversions())
	if err != nil {
		t.Fatal(err)
	}
	if body := ts.requests[len(ts.requests)-1].Body; !strings.Contains(body, `"includeConversions":true`) {
		t.Errorf("body = %s", body)
	}
	conv := st.Campaign.Data[0].Conversions
	if conv == nil || conv.Contacts == nil || conv.Contacts.TotalCount != 5 || conv.Contacts.MavCount != 1 ||
		conv.Contacts.AndroidCount != 1 || conv.Contacts.IOSCount != 1 || conv.Contacts.CR != 0.05 {
		t.Fatalf("contacts = %+v", conv)
	}
	if conv.Subscriptions == nil || conv.Subscriptions.TotalCount != 0 {
		t.Errorf("subscriptions = %+v", conv.Subscriptions)
	}
	if conv.CPAKopeks == nil || *conv.CPAKopeks != 0 || conv.CR == nil || *conv.CR != 0.05 ||
		conv.GoalType != ConversionGoalTypeContacts {
		t.Errorf("conversions = %+v", conv)
	}
	if conv.GoalHits != nil || conv.CustomGoal != nil {
		t.Errorf("у click-in кампании нет целей: %+v", conv)
	}
	if st.Campaign.TotalData.Conversions != nil || st.Creatives[0].TotalData.Conversions != nil {
		t.Error("null и отсутствие conversions должны давать nil")
	}
}

func TestStatisticsConversionsClickOutGroups(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("POST", acct+"/campaigns/555/groups/stats", jsonHandler(200, `{"groups":[
		{"id":1,"data":[],"totalData":{"conversions":{"goalHits":10,"cpaKopeks":1250,"goalType":"customGoal",
			"customGoal":{"id":42,"name":"Заявка"},"cr":0.05}}},
		{"id":2,"data":[],"totalData":{"conversions":{"goalType":"brand_new"}}}
	]}`, nil))
	c := newTestClient(t, ts)
	groups, err := c.Statistics.Groups(context.Background(), 555, "2026-11-01", "2026-11-10", []int64{1, 2}, WithConversions())
	if err != nil {
		t.Fatal(err)
	}
	if body := ts.requests[len(ts.requests)-1].Body; !strings.Contains(body, `"includeConversions":true`) {
		t.Errorf("body = %s", body)
	}
	conv := groups[0].TotalData.Conversions
	if conv == nil || conv.GoalHits == nil || *conv.GoalHits != 10 || *conv.CPAKopeks != 1250 ||
		conv.GoalType != ConversionGoalTypeCustomGoal || conv.CustomGoal == nil ||
		conv.CustomGoal.ID != 42 || conv.CustomGoal.Name != "Заявка" {
		t.Fatalf("conversions = %+v", conv)
	}
	if conv.Contacts != nil || conv.Subscriptions != nil {
		t.Errorf("у click-out кампании нет контактов и подписок: %+v", conv)
	}
	unknown := groups[1].TotalData.Conversions
	if unknown == nil || unknown.GoalType != "brand_new" || unknown.CR != nil {
		t.Errorf("неизвестный goalType должен сохраняться: %+v", unknown)
	}
}

func TestStatisticsWithoutConversionsDoesNotSendFlag(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("POST", acct+"/campaigns/555/stats", jsonHandler(200, `{"campaign":{},"groups":[],"creatives":[]}`, nil))
	ts.on("POST", acct+"/campaigns/555/groups/stats", jsonHandler(200, `{"groups":[]}`, nil))
	ts.on("POST", acct+"/campaigns/555/creatives/stats", jsonHandler(200, `{"creatives":[]}`, nil))
	c := newTestClient(t, ts)
	ctx := context.Background()
	if _, err := c.Statistics.Campaign(ctx, 555, "2026-11-01", "2026-11-10"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Statistics.Groups(ctx, 555, "2026-11-01", "2026-11-10", []int64{1}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Statistics.Creatives(ctx, 555, "2026-11-01", "2026-11-10", []int64{1}); err != nil {
		t.Fatal(err)
	}
	for _, r := range ts.requests {
		if strings.Contains(r.Body, "includeConversions") {
			t.Errorf("includeConversions не должен отправляться: %s", r.Body)
		}
	}
}

func TestStatisticsIDsLimit(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("POST", acct+"/campaigns/555/groups/stats", jsonHandler(200, `{"groups":[]}`, nil))
	ts.on("POST", acct+"/campaigns/555/creatives/stats", jsonHandler(200, `{"creatives":[]}`, nil))
	c := newTestClient(t, ts)
	ctx := context.Background()
	calls := map[string]func([]int64) error{
		"groups": func(ids []int64) error {
			_, err := c.Statistics.Groups(ctx, 555, "2026-11-01", "2026-11-10", ids)
			return err
		},
		"creatives": func(ids []int64) error {
			_, err := c.Statistics.Creatives(ctx, 555, "2026-11-01", "2026-11-10", ids)
			return err
		},
	}
	for name, call := range calls {
		if err := call(make([]int64, 5000)); err != nil {
			t.Errorf("%s: 5000 ID допустимы: %v", name, err)
		}
		for _, n := range []int{0, 5001} {
			if err := call(make([]int64, n)); !errors.Is(err, ErrValidation) {
				t.Errorf("%s: %d ID — ожидалась ErrValidation, получено %v", name, n, err)
			}
		}
	}
}

// --- swagger 1.6.0–1.7.1: стратегия, цели и посадочная кампании, ставка группы,
// посадочная и ККТУ креатива, дерево аккаунта ---

func TestCampaignStrategyGoalsLanding(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("POST", acct+"/campaigns", jsonHandler(200, `{"total":3,"campaigns":[
		{"id":1,"statusReasons":[],"topStatusReason":"","campaignStrategy":"maxConversion",
			"goals":{"clickIn":["contacts","subscriptions"],"clickOut":[42,43]},
			"landing":{"id":7,"accountId":123456789,"link":"https://example.ru/?utm=1","status":"active",
				"targetType":"external","counterId":99,"resolvedUrl":"https://example.ru/"}},
		{"id":2,"statusReasons":[],"topStatusReason":"","campaignStrategy":"brandNewStrategy",
			"goals":null,"landing":null},
		{"id":3,"statusReasons":[],"topStatusReason":""}
	]}`, nil))
	c := newTestClient(t, ts)
	page, err := c.Campaigns.List(context.Background(), ListRequest{})
	if err != nil {
		t.Fatal(err)
	}
	c1 := page.Items[0]
	if c1.CampaignStrategy != CampaignStrategyMaxConversion || c1.Goals == nil ||
		len(c1.Goals.ClickIn) != 2 || c1.Goals.ClickIn[0] != "contacts" ||
		len(c1.Goals.ClickOut) != 2 || c1.Goals.ClickOut[1] != 43 {
		t.Fatalf("campaign 1 = %+v, goals = %+v", c1, c1.Goals)
	}
	l := c1.Landing
	if l == nil || l.ID != 7 || l.AccountID != 123456789 || l.Link != "https://example.ru/?utm=1" ||
		l.Status != "active" || l.TargetType != LandingTargetTypeExternal || l.CounterID == nil ||
		*l.CounterID != 99 || l.ResolvedURL != "https://example.ru/" || l.InheritsParentLanding {
		t.Fatalf("landing = %+v", l)
	}
	c2 := page.Items[1]
	if c2.CampaignStrategy != "brandNewStrategy" || c2.Goals != nil || c2.Landing != nil {
		t.Errorf("неизвестная стратегия сохраняется, null — nil: %+v", c2)
	}
	c3 := page.Items[2]
	if c3.CampaignStrategy != "" || c3.Goals != nil || c3.Landing != nil {
		t.Errorf("отсутствующие поля — пустые значения: %+v", c3)
	}
}

func TestGroupBiddingAndMediaNative(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("POST", acct+"/groups", jsonHandler(200, `{"total":4,"groups":[
		{"id":1,"format":"mediaNative","bidding":{"mode":"manual","price":25.5}},
		{"id":2,"bidding":{"mode":"autoBid","autoBidMode":"maxBid","price":0}},
		{"id":3,"bidding":{"mode":"autoBid","autoBidMode":"minBid"}},
		{"id":4,"bidding":{"mode":"brandNewMode","autoBidMode":"brandNewAuto","price":null}}
	]}`, nil))
	c := newTestClient(t, ts)
	page, err := c.Groups.List(context.Background(), ListRequest{})
	if err != nil {
		t.Fatal(err)
	}
	g := page.Items
	if g[0].Format != GroupFormatMediaNative || g[0].Bidding == nil ||
		g[0].Bidding.Mode != GroupBiddingModeManual || g[0].Bidding.AutoBidMode != "" ||
		g[0].Bidding.Price == nil || *g[0].Bidding.Price != 25.5 {
		t.Fatalf("group 1 = %+v, bidding = %+v", g[0], g[0].Bidding)
	}
	if b := g[1].Bidding; b == nil || b.Mode != GroupBiddingModeAutoBid || b.AutoBidMode != GroupAutoBidModeMaxBid ||
		b.Price == nil || *b.Price != 0 {
		t.Errorf("price 0 — известный ноль, не nil: %+v", b)
	}
	if b := g[2].Bidding; b == nil || b.AutoBidMode != GroupAutoBidModeMinBid || b.Price != nil {
		t.Errorf("для minBid price отсутствует — nil: %+v", b)
	}
	if b := g[3].Bidding; b == nil || b.Mode != "brandNewMode" || b.AutoBidMode != "brandNewAuto" || b.Price != nil {
		t.Errorf("неизвестные режимы сохраняются: %+v", b)
	}
}

func TestCreativeLandingAndKKTUFieldValues(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("POST", acct+"/creatives", jsonHandler(200, `{"total":2,"creatives":[
		{"id":1,"link":"https://example.ru/","originUrl":"https://old.example.ru/",
			"kktuFields":[{"key":"inn","value":"7712345678"}],
			"kktuFieldValues":{"inn":"7712345678","docs":"a.pdf,b.pdf","empty":""},
			"landing":{"id":8,"accountId":1,"link":"https://www.avito.ru/brands/x","status":"active",
				"targetType":"brands_profile","counterId":null,"resolvedUrl":null,"inheritsParentLanding":true}},
		{"id":2,"kktuFieldValues":null,"landing":null}
	]}`, nil))
	c := newTestClient(t, ts)
	page, err := c.Creatives.List(context.Background(), ListRequest{})
	if err != nil {
		t.Fatal(err)
	}
	cr := page.Items[0]
	if cr.Link != "https://example.ru/" || cr.OriginURL != "https://old.example.ru/" {
		t.Errorf("link/originUrl = %q / %q", cr.Link, cr.OriginURL)
	}
	v := cr.KKTUFieldValues
	if len(v) != 3 || v["inn"] != "7712345678" || v["docs"] != "a.pdf,b.pdf" {
		t.Errorf("kktuFieldValues = %v", v)
	}
	if empty, ok := v["empty"]; !ok || empty != "" {
		t.Errorf("пустая строка должна сохраняться: %v", v)
	}
	if len(cr.KKTUFields) != 1 {
		t.Errorf("kktuFields сохраняется: %+v", cr.KKTUFields)
	}
	l := cr.Landing
	if l == nil || l.TargetType != LandingTargetTypeBrandsProfile || l.CounterID != nil ||
		l.ResolvedURL != "" || !l.InheritsParentLanding {
		t.Fatalf("landing = %+v", l)
	}
	if page.Items[1].KKTUFieldValues != nil || page.Items[1].Landing != nil {
		t.Errorf("null — nil: %+v", page.Items[1])
	}
}

const entityTreeBody = `{"campaigns":[
	{"id":75,"name":"Кампания","groups":[
		{"id":1,"name":"Группа 1","creatives":[{"id":10,"name":"Креатив"}]},
		{"id":2,"name":"Группа без креативов"}
	]},
	{"id":76,"name":"Кампания без групп"}
]}`

func TestGetEntityTreeWithoutIDs(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("GET", acct+"/entity-tree", jsonHandler(200, entityTreeBody, map[string]string{"Api-Point-Balance": "99"}))
	c := newTestClient(t, ts)
	ctx := context.Background()

	tree, err := c.Account.GetEntityTree(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if r := ts.requests[len(ts.requests)-1]; r.Method != "GET" || r.Query != "" || r.Body != "" {
		t.Errorf("без ID параметр не передаётся: %+v", r)
	}
	if len(tree.Campaigns) != 2 || tree.Campaigns[0].ID != 75 || tree.Campaigns[0].Name != "Кампания" {
		t.Fatalf("tree = %+v", tree)
	}
	g := tree.Campaigns[0].Groups
	if len(g) != 2 || g[0].Creatives[0].ID != 10 || g[0].Creatives[0].Name != "Креатив" {
		t.Fatalf("groups = %+v", g)
	}
	if g[1].Creatives == nil || len(g[1].Creatives) != 0 {
		t.Errorf("отсутствующие creatives — пустой список: %#v", g[1].Creatives)
	}
	if tree.Campaigns[1].Groups == nil || len(tree.Campaigns[1].Groups) != 0 {
		t.Errorf("отсутствующие groups — пустой список: %#v", tree.Campaigns[1].Groups)
	}

	// Пустой список равен вызову без ID: параметр не передаётся.
	if _, err := c.Account.GetEntityTree(ctx, []int64{}...); err != nil {
		t.Fatal(err)
	}
	if r := ts.requests[len(ts.requests)-1]; r.Query != "" {
		t.Errorf("пустой список не передаётся: query = %q", r.Query)
	}
	var ids []int64
	if _, err := c.Account.GetEntityTree(ctx, ids...); err != nil {
		t.Fatal(err)
	}
	if r := ts.requests[len(ts.requests)-1]; r.Query != "" {
		t.Errorf("nil-список не передаётся: query = %q", r.Query)
	}
}

func TestGetEntityTreeWithIDs(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("GET", acct+"/entity-tree", jsonHandler(200, `{"campaigns":[{"id":75,"name":"К"}]}`, nil))
	c := newTestClient(t, ts)
	ctx := context.Background()

	if _, err := c.Account.GetEntityTree(ctx, 75); err != nil {
		t.Fatal(err)
	}
	if q := ts.requests[len(ts.requests)-1].Query; q != "campaignIDs=75" {
		t.Errorf("query = %q", q)
	}
	// Повтор параметра, порядок и дубли сохраняются, ID не проверяются.
	if _, err := c.Account.GetEntityTree(ctx, 75, 320776296, 75, 0); err != nil {
		t.Fatal(err)
	}
	want := "campaignIDs=75&campaignIDs=320776296&campaignIDs=75&campaignIDs=0"
	if q := ts.requests[len(ts.requests)-1].Query; q != want {
		t.Errorf("query = %q, want %q", q, want)
	}
}

func TestGetEntityTreeEmptyAndErrors(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.enqueue("GET", acct+"/entity-tree", jsonHandler(200, `{"campaigns":[]}`, nil))
	ts.enqueue("GET", acct+"/entity-tree", jsonHandler(200, `{}`, nil))
	ts.enqueue("GET", acct+"/entity-tree", jsonHandler(403, `{"code":"403","message":"forbidden"}`, nil))
	c := newTestClient(t, ts)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		tree, err := c.Account.GetEntityTree(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if tree.Campaigns == nil || len(tree.Campaigns) != 0 {
			t.Errorf("пустое дерево — пустой список: %#v", tree.Campaigns)
		}
	}
	if _, err := c.Account.GetEntityTree(ctx); !IsAccessDenied(err) {
		t.Errorf("ожидалась 403, получено %v", err)
	}
}

func TestContractBuilderFlagsOptional(t *testing.T) {
	service, err := ServiceContract().Advertiser(1).CounterpartyType(CounterpartyDirectWithAdvertiser).
		Subject(ContractSubjectDistribution).Date("2026-12-01").Number("A-1").
		Intermediary(map[string]any{"inn": "1"}).Build()
	if err != nil {
		t.Fatalf("service без флагов валиден: %v", err)
	}
	intermediary, err := IntermediaryContract().Advertiser(1).CounterpartyType(CounterpartyDirectWithAdvertiser).
		Subject(ContractSubjectMediation).Object(ContractActionCommercial).Date("2026-12-01").Number("N-1").
		Intermediary(map[string]any{"inn": "1"}).Build()
	if err != nil {
		t.Fatalf("intermediary без флагов валиден: %v", err)
	}
	for name, body := range map[string]map[string]any{"service": service, "intermediary": intermediary} {
		for _, k := range []string{"isReportingRequired", "isFundsAllocationToPrincipal"} {
			if _, ok := body[k]; ok {
				t.Errorf("%s: не заданный %s не должен попадать в тело: %v", name, k, body)
			}
		}
	}

	explicit, err := IntermediaryContract().Advertiser(1).CounterpartyType(CounterpartyDirectWithAdvertiser).
		Subject(ContractSubjectMediation).Object(ContractActionCommercial).Date("2026-12-01").Number("N-1").
		ReportingRequired(false).FundsAllocationToPrincipal(true).
		Intermediary(map[string]any{"inn": "1"}).Build()
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := explicit["isReportingRequired"]; !ok || v != false {
		t.Errorf("явный false передаётся как есть: %v", explicit)
	}
	if v, ok := explicit["isFundsAllocationToPrincipal"]; !ok || v != true {
		t.Errorf("явный true передаётся как есть: %v", explicit)
	}
}

func TestContractsFilterPartyShape(t *testing.T) {
	ts := newTestServer()
	defer ts.close()
	ts.on("POST", "/token", tokenHandler("t"))
	ts.on("POST", acct+"/contracts", jsonHandler(200, `{"total":0,"contracts":[]}`, nil))
	c := newTestClient(t, ts)
	ctx := context.Background()

	short := NewContractsFilter().Clients([]int64{11, 12}).Contractors([]int64{21})
	if _, err := c.Contracts.List(ctx, ListRequest{Filter: short.Map()}); err != nil {
		t.Fatal(err)
	}
	var sent struct {
		Filter map[string]json.RawMessage `json:"filter"`
	}
	if err := json.Unmarshal([]byte(ts.requests[len(ts.requests)-1].Body), &sent); err != nil {
		t.Fatal(err)
	}
	if got := string(sent.Filter["clients"]); got != `{"ids":[11,12]}` {
		t.Errorf("clients = %s, ожидался объект {\"ids\":[...]}", got)
	}
	if got := string(sent.Filter["contractors"]); got != `{"ids":[21]}` {
		t.Errorf("contractors = %s", got)
	}

	full := NewContractsFilter().
		ClientsBy(NewAdvertisersFilter().INNs([]string{"7712345678"}).Roles([]string{LegalRoleAdvertiser})).
		ContractorsBy(NewAdvertisersFilter().IDs([]int64{21}).Roles([]string{LegalRoleAgency}))
	if _, err := c.Contracts.List(ctx, ListRequest{Filter: full.Map()}); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(ts.requests[len(ts.requests)-1].Body), &sent); err != nil {
		t.Fatal(err)
	}
	if got := string(sent.Filter["clients"]); got != `{"inns":["7712345678"],"roles":["rd"]}` {
		t.Errorf("clients = %s", got)
	}
	if got := string(sent.Filter["contractors"]); got != `{"ids":[21],"roles":["ra"]}` {
		t.Errorf("contractors = %s", got)
	}

	cleared := NewContractsFilter().Clients([]int64{1}).ClientsBy(nil)
	if _, ok := cleared.Map()["clients"]; ok {
		t.Errorf("ClientsBy(nil) снимает отбор: %v", cleared.Map())
	}
}
