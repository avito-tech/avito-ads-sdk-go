# Avito Ads Go SDK

[![CI](https://github.com/avito-tech/avito-ads-sdk-go/actions/workflows/ci.yml/badge.svg)](https://github.com/avito-tech/avito-ads-sdk-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/avito-tech/avito-ads-sdk-go.svg)](https://pkg.go.dev/github.com/avito-tech/avito-ads-sdk-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/avito-tech/avito-ads-sdk-go)](https://goreportcard.com/report/github.com/avito-tech/avito-ads-sdk-go)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Go SDK для API **Авито Реклама** (Avito Ads API).

- [Об Авито Реклама](http://avito.ru/ads)
- [Возможности API Авито Реклама](https://ads-help.avito.com/external/api)
- [Техническая документация API](https://developers.avito.ru/api-catalog/ads/documentation)

Покрывает все основные методы API: аккаунт, баланс и дерево кампаний, дочерние аккаунты и переводы средств, рекламодателей, договоры, кампании, группы объявлений, креативы, статистику, счётчики сайтов и их цели, управление пользователями. Построен **только на стандартной библиотеке** — никаких внешних зависимостей, поэтому встраивается в любой проект и не конфликтует с вашим набором библиотек.

## Версия

Версия SDK равна версии публичного API (swagger): SDK `1.8.0` реализует swagger `1.8.0`.

```go
fmt.Println(avito.Version, avito.APIVersion) // 1.8.0 1.8.0
```

Спецификация, по которой собран SDK, лежит в [`openapi.json`](openapi.json).

## Возможности

- **Без зависимостей** — только stdlib (`net/http`, `encoding/json`).
- Идиоматичный Go: `context.Context` во всех методах, функциональные опции, дженерики для пагинации.
- OAuth2 `client_credentials`: автоматическое получение, кэширование и обновление токена.
- Окружения **production** и **sandbox**.
- Автоповторы при `429`/`5xx` (экспоненциальный backoff, учёт `Retry-After`) и обновление токена при `401`.
- Типизированные модели и ошибки; классификация через `errors.As` / хелперы `IsNotFound`, `IsRateLimit`, ….
- Постраничная выборка и обход всех страниц одним вызовом.
- Потокобезопасный клиент: создавайте один раз и переиспользуйте.

## Установка

```bash
go get github.com/avito-tech/avito-ads-sdk-go/avito
```

Требуется Go 1.21+.

## Быстрый старт

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/avito-tech/avito-ads-sdk-go/avito"
)

func main() {
	client, err := avito.NewClient(
		"ВАШ_CLIENT_ID",
		"ВАШ_CLIENT_SECRET",
		123456789,            // accountID — идентификатор рекламного аккаунта
		avito.WithProduction(), // или avito.WithSandbox()
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	balance, err := client.Account.GetBalance(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Баланс: %d ₽, бонусы: %d\n", balance.Balance, balance.BonusBalance)
}
```

`accountID` задаётся один раз и подставляется во все запросы; токен привязан к этому аккаунту.

### Из переменных окружения

```go
client, err := avito.NewFromEnv() // читает AVITO_ADS_CLIENT_ID/SECRET/ACCOUNT_ID и др.
```

Переменные: `AVITO_ADS_CLIENT_ID`, `AVITO_ADS_CLIENT_SECRET`, `AVITO_ADS_ACCOUNT_ID` (обязательные); `AVITO_ADS_ENVIRONMENT` (`production`/`sandbox`), `AVITO_ADS_MAX_RETRIES`, `AVITO_ADS_TIMEOUT_SECONDS`, `AVITO_ADS_TOKEN_LEEWAY_SECONDS` (необязательные).

## Опции клиента

```go
client, _ := avito.NewClient(id, secret, accountID,
	avito.WithSandbox(),
	avito.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}),
	avito.WithMaxRetries(4),
	avito.WithRetryBaseWait(time.Second),
	avito.WithTokenLeeway(60*time.Second),
	avito.WithTokenStorage(myStorage), // своё хранилище токена (например, Redis)
	avito.WithUserAgent("my-app/1.0"),
)
```

### User-Agent

По умолчанию SDK отправляет `User-Agent: avito-ads-sdk-go/<версия>` (например,
`avito-ads-sdk-go/1.8.0`) — и в запрос токена, и в запросы к API. `WithUserAgent` не заменяет
метку SDK, а добавляет своё значение перед ней:

| Опция | Заголовок |
|---|---|
| не задана | `avito-ads-sdk-go/1.8.0` |
| `WithUserAgent("my-app/1.0")` | `my-app/1.0 avito-ads-sdk-go/1.8.0` |
| `WithUserAgent("my-app/1.0 avito-ads-sdk-go/1.8.0")` | без изменений (метка не дублируется) |

| Окружение | Базовый адрес |
|---|---|
| `WithProduction()` (по умолчанию) | `https://api.avito.ru/ads/` |
| `WithSandbox()` | `https://api.avito.ru/ads-sandbox/` |

## Основные операции

```go
ctx := context.Background()

// Аккаунт
account, _ := client.Account.Get(ctx)
balance, _ := client.Account.GetBalance(ctx)

// Дерево кампаний, групп и креативов (ID и названия): всё дерево или выбранные кампании
tree, _ := client.Account.GetEntityTree(ctx)
tree, _ = client.Account.GetEntityTree(ctx, 555, 556)

// Дочерние аккаунты и переводы (сумма >= 1)
children, _ := client.ChildAccount.List(ctx)
_ = client.ChildAccount.TransferFunds(ctx, 987654321, 5000)

// Рекламодатели
created, _ := client.Advertisers.Create(ctx, avito.AdvertiserInput{
	INN: "7712345678", ShortName: "ООО Реклама", LongName: "ООО «Реклама»",
	OGRN: "1177746123456", LegalAddress: "…", ActualAddress: "…",
	LegalRole: avito.LegalRoleAdvertiser, LegalType: avito.LegalTypeUL, KPP: "771701001",
})

// Кампании / группы / креативы
_ = client.Groups.ChangeBudget(ctx, 555, 100000) // только ручная ставка, значение >= 1
_ = client.Groups.ChangePrice(ctx, 555, 25)

// Статистика (период <= 100 дней, даты YYYY-MM-DD; до 5000 ID групп или креативов)
stats, _ := client.Statistics.Campaign(ctx, 555, "2025-01-01", "2025-01-31")
fmt.Println(stats.Campaign.TotalData.Views, stats.Campaign.TotalData.Clicks)

// Конверсии кампании и групп (у креативов API их не возвращает)
stats, _ = client.Statistics.Campaign(ctx, 555, "2025-01-01", "2025-01-31", avito.WithConversions())
if c := stats.Campaign.TotalData.Conversions; c != nil && c.CPAKopeks != nil {
	fmt.Println(c.GoalType, *c.CPAKopeks) // contacts | subscriptions | customGoal; nil — значения нет
}

// Пользователи
_ = client.Users.Add(ctx, 42, avito.UserRoleAdmin)
_ = client.Users.Delete(ctx, 42)
```

## Кампании, группы и креативы

### Статус и причины статуса

У кампании, группы и креатива есть `Status`, `StatusReasons` (все коды причин, `[]` — причин нет)
и `TopStatusReason` (главная причина, `""` — не определена).

```go
_ = client.Campaigns.Iterate(ctx, avito.ListRequest{}, func(c avito.Campaign) bool {
	switch c.Status {
	case avito.CampaignStatusWillLaunchSoon, avito.CampaignStatusPartiallyActive:
		fmt.Println(c.Name, "скоро запустится или работает частично")
	case avito.CampaignStatusPaused:
		if c.TopStatusReason != "" {
			fmt.Println(c.Name, "на паузе, причина:", c.TopStatusReason)
		}
		fmt.Println("все причины:", c.StatusReasons)
	default:
		// Новые статусы и коды причин приходят как есть — предусмотрите ветку по умолчанию.
	}
	return true
})
```

SDK не проверяет значения перечислений в ответах: если API вернёт статус, код причины или
периодичность бюджета, которых нет в константах SDK, значение сохранится в поле без ошибки.

### Дерево аккаунта

`Account.GetEntityTree` возвращает кампании с вложенными группами и креативами — у каждой
сущности ID и название. Без аргументов — всё дерево аккаунта, с ID — только эти кампании.
Пустой список равен вызову без ID. Дубли, чужие и несуществующие ID API молча пропускает.
За вызов передавайте до ~1000 ID: длинный адрес запроса сервер отклоняет (414).

```go
tree, err := client.Account.GetEntityTree(ctx)
if err != nil {
	log.Fatal(err)
}
for _, c := range tree.Campaigns {
	for _, g := range c.Groups { // пустой список, если групп нет
		fmt.Println(c.Name, "/", g.Name, "— креативов:", len(g.Creatives))
	}
}
```

### Стратегия, цели и посадочная страница

```go
_ = client.Campaigns.Iterate(ctx, avito.ListRequest{}, func(c avito.Campaign) bool {
	if c.CampaignStrategy == avito.CampaignStrategyMaxConversion && c.Goals != nil {
		fmt.Println(c.Name, "цели на Авито:", c.Goals.ClickIn, "цели счётчика:", c.Goals.ClickOut)
	}
	if c.Landing != nil { // nil — посадочной нет
		fmt.Println("переход:", c.Landing.Link, c.Landing.TargetType)
	}
	return true
})
```

`Landing` есть у кампании и креатива: `Link` — готовая актуальная ссылка, `TargetType` —
`external`, `item`, `user_profile`, `brands_profile` или `brandspace` (константы
`LandingTargetType*`, новое значение сохранится как есть). Ссылка креатива — `Creative.Link`;
`Creative.OriginURL` устарело. Значения полей ККТУ креатива — словарь `Creative.KKTUFieldValues`
(ID поля → строка), прежнее представление `KKTUFields` сохраняется.

### Ставка группы

`Group.Bidding` — сохранённая настройка ставки: `Mode` (`manual` или `autoBid`), `AutoBidMode`
(`minBid` или `maxBid`) и `Price` — ставка или верхняя граница автоставки в рублях с НДС с
копейками (`*float64`: для `minBid` — `nil`).

```go
if b := group.Bidding; b != nil && b.Mode == avito.GroupBiddingModeAutoBid && b.Price != nil {
	fmt.Printf("автоставка %s, граница %.2f ₽\n", b.AutoBidMode, *b.Price)
}
```

### Бюджет кампании: nil вместо нуля

`Campaign.Budget` и `Campaign.BudgetKopeks` — `*int64`. Если у групп кампании разная
периодичность бюджета (`BudgetFrequency == avito.CampaignBudgetFrequencyMixed`), API не
возвращает сумму и поле равно `nil`. У кампании без бюджета приходит `0`.

```go
switch {
case c.Budget == nil:
	fmt.Println("бюджет не суммируется:", c.BudgetFrequency) // mixed
default:
	fmt.Printf("бюджет %d ₽ (%s)\n", *c.Budget, c.BudgetFrequency)
}
```

`Balance.Balance` и `Balance.BonusBalance` — целые рубли без копеек. Точные суммы в копейках: `Balance.BalanceKopeks`, `Balance.BonusBalanceKopeks`,
`StatsData.SpendKopeks`, `StatsData.SpendBonusKopeks`, `Campaign.BudgetKopeks`,
`Group.BudgetKopeks`, `Group.PriceKopeks`.

### Частотные ограничения группы

```go
for _, r := range group.FrequencyRules {
	if r.Period == avito.FrequencyPeriodNoLimit {
		continue
	}
	fmt.Printf("не более %d показов за %s\n", r.Count, r.Period)
}
```

`Group.FrequencyCount` и `Group.FrequencyPeriod` устарели (соответствуют первому правилу).
Периодичность бюджета группы — `Group.BudgetFrequency` (`daily` или `entirePeriod`).

### Конфликт при изменении бюджета и ставки

`ChangeBudget` и `ChangePrice` возвращают 409, если изменение нельзя применить в текущем
состоянии группы:

```go
if err := client.Groups.ChangePrice(ctx, 555, 25); avito.IsConflict(err) {
	// например, у группы автоматическое управление ставкой
}
```

### Песочница: тестовый аккаунт

`LegalType` обязателен. Ответ 207 — успех с предупреждениями: аккаунт создан, но часть
подготовки не выполнена.

```go
created, err := client.Account.CreateSandboxAccount(ctx, avito.SandboxAccountInput{
	INN: "7712345678", ShortName: "Тест", LongName: "ООО «Тест»", OGRN: "1177746123456",
	LegalAddress: "Москва", LegalType: avito.LegalTypeUL,
	Contact: map[string]any{"name": "Иван Иванов", "phone": "+79990000000"},
})
if err == nil && len(created.Warnings) > 0 {
	log.Println("аккаунт подготовлен не полностью:", created.Warnings)
}
```

### Дочерний аккаунт

`ChildAccount.CreateNonpayerChild(ctx, shortName, selfAdvertisingEnabled)` — `shortName` до 63
символов; `selfAdvertisingEnabled` разрешает рекламировать родительский аккаунт (в API по
умолчанию `true`, SDK передаёт значение явно).

## Договоры

`ContractBuilder` проверяет поля по типу договора ещё до запроса (`Build` возвращает
`avito.ErrValidation`):

| Тип | Обязательно | Нельзя передавать |
|---|---|---|
| `service` | `subject`, `date` | `cid` |
| `intermediary` | `subject`, `object`, `date` | `cid` |
| `external` | `cid` | `parentId`, `number`, `subject`, `object` |

`number` необязателен для `service` и `intermediary`. Флаги `ReportingRequired` и
`FundsAllocationToPrincipal` необязательны: без вызова поле не передаётся и API подставит
`false`, явно заданное значение (в том числе `false`) уходит как есть.

```go
builder := avito.IntermediaryContract().
	Advertiser(987654321).
	CounterpartyType(avito.CounterpartyDirectWithAdvertiser).
	Subject(avito.ContractSubjectMediation).
	Object(avito.ContractActionCommercial).
	ReportingRequired(true).
	FundsAllocationToPrincipal(false).
	Date("2025-01-15").
	Number("ДА-2025/01").
	Intermediary(map[string]any{
		"shortName": "ООО Реклама", "inn": "7712345678",
		"ogrn": "1177746123456", "kpp": "771701001",
		"legalAddress": "…", "actualAddress": "…", "legalType": avito.LegalTypeUL,
	})

created, err := client.Contracts.Create(ctx, builder)
```

Также доступны `avito.ServiceContract()` и `avito.ExternalContract("CID")`. Доп. соглашение — через `.ParentID(...)` (без `Intermediary`).

Фильтр договоров по сторонам: `Clients(ids)` и `Contractors(ids)` — по ID, `ClientsBy` и
`ContractorsBy` — полным фильтром стороны (ID, ИНН, роли) на основе `AdvertisersFilter`.

```go
f := avito.NewContractsFilter().
	Clients([]int64{987654321}).
	ContractorsBy(avito.NewAdvertisersFilter().INNs([]string{"7712345678"}))
page, _ := client.Contracts.List(ctx, avito.ListRequest{Filter: f.Map()})
```

## Счётчики и цели

`client.Counters` — счётчики сайтов аккаунта и цели счётчиков: список, создание и изменение.
Удалить счётчик или цель через API нельзя.

```go
// Счётчики аккаунта (по 100 на страницу, до 200; иконки сайтов — WithFavicon: true)
page, err := client.Counters.List(ctx, avito.CounterListRequest{})
if err != nil {
	log.Fatal(err)
}
for _, c := range page.Items {
	fmt.Println(c.ID, c.Name, c.MainDomain, c.Status) // active | no_data | unknown
	if c.LastEventAt == nil {
		fmt.Println("  событий ещё не было")
	}
}
if len(page.Items) == 0 {
	return
}
counterID := page.Items[0].ID

// Цель «JS-событие»: срабатывает на событие lead_form_sent на сайте
goalID, err := client.Counters.CreateGoal(ctx, counterID, avito.CreateGoalRequest{
	Name:                "Заявка с сайта",
	TargetType:          avito.CounterGoalTargetTypeApplicationFillingOut,
	OccurrenceCondition: avito.JSEventCondition("lead_form_sent"),
})
if err != nil {
	log.Fatal(err)
}

// Переименование: передаются только заданные поля, тип цели не меняется
err = client.Counters.UpdateGoal(ctx, counterID, goalID, avito.UpdateGoalRequest{
	Name: avito.Ptr("Заявка из формы в подвале"),
})
```

- **Списки.** `List` и `ListGoals` принимают `Page` (≥ 1) и `Limit` (1–200, по умолчанию 100,
  как в API). API не возвращает общее число: `Total` всегда `0`, а `HasNextPage()` сообщает, что
  страница заполнена целиком. `Iterate` и `IterateGoals` запрашивают страницы по 200, пока
  страница полная.
- **Лимит API — 10 запросов в минуту на каждый метод счётчиков** (у остальных методов — 500).
  На ответ 429 SDK делает паузу и повторяет запрос в пределах `WithMaxRetries`, поэтому обход
  большого числа страниц может идти медленно.
- **Счётчик.** `Create` принимает `MainDomain` (с `http://` или `https://`, до 100 символов) и
  необязательное `Name` — без него API возьмёт заголовок сайта или домен; возвращает ID счётчика.
  Вместе со счётчиком создаётся цель «Визит». `Update` меняет `Name`, `EcomEnabled` (сбор
  событий электронной торговли) и `DataLayerName`: в запрос попадают только поля, отличные от
  `nil` (`avito.Ptr(false)` тоже передаётся), а пустой запрос SDK отклоняет до отправки.
  Вернуть `DataLayerName` к имени по умолчанию через API нельзя.
- **Цель.** Условие срабатывания — `avito.PageViewCondition("https://example.com/thanks*")`
  (просмотр страницы по маске адреса), `avito.JSEventCondition("имя")` (JS-событие) или
  `avito.VisitCondition()` (визит); можно заполнить поля `avito.CounterGoalCondition` вручную.
  Тип цели — константы `CounterGoalTargetType*` (`purchase`, `subscription`,
  `application_filling_out`, `contact`, `registration`, `visit`, `ecom`) или строка. Цели
  электронной торговли API создаёт сам, когда приходят события. `UpdateGoal` меняет `Name` и
  `TargetType`, условие срабатывания не меняется.
- **Поля без значения.** `LastEventAt`, `Favicon`, `EcomEnabled`, `DataLayerName` и поля
  условия — указатели: `nil`, если API вернул `null`. Новые значения статусов, типов цели и
  типов события сохраняются строкой.

## Пагинация

```go
// Постранично
page, _ := client.Campaigns.List(ctx, avito.ListRequest{Limit: 50, Page: 1})
fmt.Println(page.Total, page.APIPointBalance)
for _, c := range page.Items {
	fmt.Println(c.ID, c.Name)
}

// Все страницы одним вызовом (верните false, чтобы остановиться досрочно)
_ = client.Campaigns.Iterate(ctx, avito.ListRequest{}, func(c avito.Campaign) bool {
	fmt.Println(c.Name)
	return true
})
```

### Фильтры

```go
f := avito.NewCampaignsFilter().
	Statuses([]string{avito.CampaignStatusActive, avito.CampaignStatusPartiallyActive}).
	ContractIDs([]int64{10, 20}).
	CreatedAt(avito.DateRange{From: "2025-01-01", To: "2025-01-31"})

page, _ := client.Campaigns.List(ctx, avito.ListRequest{Filter: f.Map()})
```

Пустой фильтр корректно сериализуется в JSON-объект `{}`, как требует API.

## Права ключа

Права API-ключа выбираются в кабинете при создании или изменении ключа (**Аккаунт → API**) и
в запросе токена не передаются. Если ключу не хватает права, API отвечает 403
(`avito.IsAccessDenied(err)`). Право `public` есть у любого действующего ключа аккаунта.

| Метод SDK | Право |
|---|---|
| `Account.Get`, `Account.GetEntityTree` | `public` |
| `Account.GetBalance` | `billing.read` |
| `Account.CreateSandboxAccount` | не проверяется (только песочница) |
| `ChildAccount.List` | `account.read` |
| `ChildAccount.ListWithBalances` | `account.read` и `billing.read` |
| `ChildAccount.CreateNonpayerChild` | `account.write` |
| `ChildAccount.TransferFunds`, `ChildAccount.TransferBonus` | `billing.write` |
| `Users.List` | `account.read` |
| `Users.Add`, `Users.SetRole`, `Users.Delete` | `account.write` |
| `Advertisers.List`, `Contracts.List` (и `Iterate`) | `advertiser.read` |
| `Advertisers.Create`, `Contracts.Create`, `Contracts.CreateRaw` | `advertiser.write` |
| `Campaigns.List`, `Groups.List`, `Creatives.List` (и `Iterate`) | `campaign.read` |
| `Groups.ChangeBudget`, `Groups.ChangePrice` | `campaign.write` |
| `Statistics.Campaign`, `Statistics.Groups`, `Statistics.Creatives` | `stats.read` |
| `Counters.List`, `Counters.ListGoals` (и `Iterate`, `IterateGoals`) | `counter.read` |
| `Counters.Create`, `Counters.Update`, `Counters.CreateGoal`, `Counters.UpdateGoal` | `counter.write` |

Подробнее — в разделе «Авторизация» [технической документации API](https://developers.avito.ru/api-catalog/ads/documentation).

## Обработка ошибок

```go
balance, err := client.Account.GetBalance(ctx)
switch {
case err == nil:
	// ок
case avito.IsRateLimit(err):
	var apiErr *avito.APIError
	errors.As(err, &apiErr)
	time.Sleep(time.Duration(apiErr.RetryAfter) * time.Second)
case avito.IsNotFound(err):
	// 404
default:
	var apiErr *avito.APIError
	if errors.As(err, &apiErr) {
		log.Printf("API %d (%s): %s", apiErr.StatusCode, apiErr.Code, apiErr.Message)
	}
}
```

Хелперы: `IsBadRequest`, `IsAuthentication`, `IsAccessDenied` (403: ключу не хватает права), `IsNotFound`, `IsConflict` (409), `IsRateLimit`, `IsServerError`. Ошибки валидации на стороне клиента оборачивают `avito.ErrValidation` (проверяйте через `errors.Is`). Если успешный ответ API не удаётся разобрать, возвращается ошибка `avito: не удалось разобрать ответ: …` (не `*APIError`; исходная ошибка JSON доступна через `errors.As`).

## Интеграция в популярные фреймворки

Клиент потокобезопасен — создайте его один раз при старте и передавайте в обработчики. Зависимостей у SDK нет, поэтому он не повлияет на ваш `go.mod`.

**net/http** — рабочий пример в [`examples/httpserver`](examples/httpserver).

**Gin**

```go
r := gin.Default()
client, _ := avito.NewFromEnv()
r.GET("/balance", func(c *gin.Context) {
	b, err := client.Account.GetBalance(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"balance": b.Balance})
})
```

**Echo**

```go
e := echo.New()
client, _ := avito.NewFromEnv()
e.GET("/balance", func(c echo.Context) error {
	b, err := client.Account.GetBalance(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusBadGateway, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]any{"balance": b.Balance})
})
```

**Fiber**

```go
app := fiber.New()
client, _ := avito.NewFromEnv()
app.Get("/balance", func(c *fiber.Ctx) error {
	b, err := client.Account.GetBalance(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, err.Error())
	}
	return c.JSON(fiber.Map{"balance": b.Balance})
})
```

**Chi**

```go
r := chi.NewRouter()
client, _ := avito.NewFromEnv()
r.Get("/balance", func(w http.ResponseWriter, req *http.Request) {
	b, err := client.Account.GetBalance(req.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"balance": b.Balance})
})
```

Для DI-контейнеров (`uber/fx`, `google/wire`) предоставьте `*avito.Client` как singleton-провайдер через `avito.NewFromEnv`.

## Примеры

В каталоге [`examples/`](examples): `quickstart`, `pagination`, `contracts`, `httpserver`.

```bash
AVITO_ADS_CLIENT_ID=… AVITO_ADS_CLIENT_SECRET=… AVITO_ADS_ACCOUNT_ID=… \
AVITO_ADS_ENVIRONMENT=sandbox go run ./examples/quickstart
```

## Разработка

```bash
go test ./...           # тесты (используют httptest, без обращений к сети)
go vet ./...
gofmt -l .              # проверка форматирования
go test ./... -race     # тесты с детектором гонок
```

## Лицензия

[MIT](LICENSE).
