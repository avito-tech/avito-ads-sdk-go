# Changelog

Все заметные изменения в этом проекте документируются в этом файле.

Формат основан на [Keep a Changelog](https://keepachangelog.com/ru/1.0.0/),
проект придерживается [семантического версионирования](https://semver.org/lang/ru/).

Версия SDK равна версии публичного API. Здесь описаны изменения SDK; изменения самого API —
в [официальном changelog API Авито Рекламы](https://www.avito.ru/developers/api-catalog/ads/changelog), ссылки на его записи
есть в каждом релизе начиная с 1.4.0.

## [1.8.0] — 2026-12-18

Синхронизация с публичным swagger 1.8.0.

Изменения API:

- [2026-12-14](https://www.avito.ru/developers/api-catalog/ads/changelog#info/2026-12-14) — swagger 1.8.0, методы счётчиков и целей счётчика.

### Added
- Сервис `Counters` (`*CounterService`) — счётчики сайтов и цели счётчиков:
  - `List(ctx, CounterListRequest) (PaginatedResult[Counter], error)` и
    `Iterate(ctx, CounterListRequest, yield func(Counter) bool) error` — право `counter.read`;
  - `Create(ctx, CreateCounterRequest) (int64, error)` — возвращает ID счётчика, вместе со
    счётчиком создаётся цель «Визит»; `Update(ctx, counterID, UpdateCounterRequest) error` —
    право `counter.write`;
  - `ListGoals(ctx, counterID, GoalListRequest) (PaginatedResult[CounterGoal], error)` и
    `IterateGoals(ctx, counterID, GoalListRequest, yield func(CounterGoal) bool) error` — право
    `counter.read`;
  - `CreateGoal(ctx, counterID, CreateGoalRequest) (int64, error)` и
    `UpdateGoal(ctx, counterID, goalID, UpdateGoalRequest) error` — право `counter.write`.
- Модели `Counter`, `CounterGoal`, `CounterGoalCondition`. Поля, которые API может вернуть как
  `null` (`LastEventAt`, `Favicon`, `EcomEnabled`, `DataLayerName`, поля условия), — указатели.
- Типы с константами: `CounterStatus` (`active`, `no_data`, `unknown`), `CounterGoalStatus`
  (`active`, `no_data`, `unknown`), `CounterGoalTargetType` (`purchase`, `subscription`,
  `application_filling_out`, `contact`, `registration`, `visit`, `ecom`),
  `CounterGoalOccurrenceType` (`pageView`, `jsGoal`, `visit`, `ecom`). Неизвестные значения
  сохраняются строкой.
- Конструкторы условия цели: `PageViewCondition(urlMask)`, `JSEventCondition(goalName)`,
  `VisitCondition()` — SDK передаёт `pageView`, `jsGoal`, `visit`. Условие можно собрать и
  вручную из полей `CounterGoalCondition`.
- `Ptr[T](v) *T` — указатель для необязательных полей запросов: `avito.Ptr("имя")`,
  `avito.Ptr(false)`.
- Списки счётчиков и целей: `Page` ≥ 1, `Limit` 1–200 (`CounterMaxLimit`), по умолчанию 100
  (`CounterDefaultLimit`), как в API; `Iterate` и `IterateGoals` — по 200. Иконки сайтов — только
  при `CounterListRequest.WithFavicon`. API не возвращает общее число: `Total` равен 0, а
  `HasNextPage()` сообщает, что страница заполнена целиком; обход идёт до неполной страницы.
  Границы проверяются до запроса (`ErrValidation`).
- `Update` и `UpdateGoal` передают только заданные поля (не `nil`); если не задано ни одно,
  возвращается `ErrValidation` без запроса к API. Ответ `204` без тела.
- Лимит API — 10 запросов в минуту на каждый метод счётчиков; на 429 SDK делает паузу и
  повторяет запрос в пределах `WithMaxRetries`.
- README: раздел «Счётчики и цели», права `counter.read` и `counter.write` в разделе «Права ключа».

### Fixed
- Списки кампаний, групп, креативов, рекламодателей и договоров (`List` и `Iterate`) больше не
  теряют ошибку разбора ответа. Раньше, если `total` или список в ответе не совпадали со схемой,
  возвращалась пустая или неполная страница без ошибки; теперь — ошибка
  `avito: не удалось разобрать ответ: …`, как у остальных методов (исходная ошибка JSON доступна
  через `errors.As`).
- `ContractBuilder` проверяет поля по таблице «Что обязательно по типу» документации API:
  `number` необязателен для `service` и `intermediary` и не передаётся для `external`
  ([#5](https://github.com/avito-tech/avito-ads-sdk-go/pull/5), спасибо @arbachak); для
  `external` нельзя передавать также `subject` и `object`. Ошибка о незаполненных полях называет
  все обязательные поля типа (у `intermediary` — `subject, object, date`).
- Сообщение ошибки API с телом не в формате JSON больше не теряется: ответы 400 методов
  счётчиков приходят простым текстом (например, `counter with this domain already exists for
  this account`). Такой текст без пробелов по краям, не длиннее 1000 символов (длинный обрезается
  с «…»), попадает в `APIError.Message`; для JSON-строки — её значение. JSON-объект по-прежнему
  даёт `Code` и `Message`; пустое тело, `null` и объект без `message` — общее сообщение
  «ошибка API (HTTP N)».

## [1.7.1] — 2026-12-09

Синхронизация с публичным swagger 1.7.1 (включает изменения 1.6.0, 1.6.1 и 1.7.0).

Изменения API:

- [2026-12-08](https://www.avito.ru/developers/api-catalog/ads/changelog#info/2026-12-08) — swagger 1.7.1, `campaignIDs` в дереве аккаунта необязателен;
- [2026-11-26](https://www.avito.ru/developers/api-catalog/ads/changelog#info/2026-11-26) — swagger 1.6.1, уточнения описаний;
- [2026-11-25](https://www.avito.ru/developers/api-catalog/ads/changelog#info/2026-11-25) — swagger 1.6.0 и 1.7.0: стратегия, цели и посадочная в списках, дерево аккаунта, права ключа.

### Added
- `Account.GetEntityTree(ctx, campaignIDs ...int64) (*EntityTree, error)` — дерево кампаний,
  групп и креативов аккаунта (`EntityTree` → `CampaignTreeNode` → `GroupTreeNode` →
  `CreativeTreeNode`, у каждого `ID` и `Name`). Без ID — всё дерево аккаунта, с ID — только эти
  кампании (параметр `campaignIDs` повторяется). Пустой список равен вызову без ID. Списки
  `Campaigns`, `Groups`, `Creatives` не бывают nil. Право `public`.
- `Campaign`: `CampaignStrategy` (тип `CampaignStrategy`: `maxClicks`, `maxConversion`,
  `maxImpressions`, `maxReach`), `Goals *CampaignGoals` (`ClickIn []string` — типы действий на
  Авито, `ClickOut []int64` — ID целей счётчика), `Landing *Landing`.
- `Group.Bidding *GroupBidding`: `Mode` (тип `GroupBiddingMode`: `manual`, `autoBid`),
  `AutoBidMode` (тип `GroupAutoBidMode`: `minBid`, `maxBid`), `Price *float64` — рубли с НДС с
  копейками, nil для `minBid`.
- `Creative`: `Landing *Landing`, `KKTUFieldValues map[string]string` (ID поля ККТУ → строка;
  `KKTUFields` сохраняется).
- Тип `Landing`: `ID`, `AccountID`, `Link` (готовая ссылка), `Status`, `TargetType` (тип
  `LandingTargetType`, константы `external`, `item`, `user_profile`, `brands_profile`,
  `brandspace`), `CounterID *int64`, `ResolvedURL`, `InheritsParentLanding`.
- `GroupFormatMediaNative` (`mediaNative`).
- Право ключа — в описании каждого метода; раздел README «Права ключа» (метод SDK → право);
  `IsAccessDenied` описывает 403 как нехватку права ключа.

Неизвестные значения новых перечислений сохраняются строкой, без ошибки.

### Deprecated
- `Creative.OriginURL` — устарело в API, ссылка креатива — `Creative.Link`. Поле работает.

### Changed
- Описания методов по swagger 1.6.1: `Balance.Balance` и `BonusBalance` — целые рубли без
  копеек (точная сумма — `*Kopeks`); `shortName` дочернего аккаунта — до 63 символов, флаг
  `isSelfAdvertisingEnabled` в API по умолчанию `true` (`CreateNonpayerChild` по-прежнему
  передаёт его явно, сигнатура не меняется); форматы ИНН, КПП, ОГРН в `AdvertiserInput`;
  тестовые сущности песочницы создаются асинхронно и могут появиться позже.
- `ContractBuilder`: `ReportingRequired` и `FundsAllocationToPrincipal` необязательны для всех
  типов договоров (в API по умолчанию `false`). Не заданный флаг в тело не попадает, явно
  заданный (в том числе `false`) передаётся как есть. Раньше `Build` требовал
  `isReportingRequired` для `service` и `intermediary` и `isFundsAllocationToPrincipal` для
  `intermediary`.
- Необязательные `limit`, `page`, `filter` в списках (swagger 1.6.1) поведение SDK не меняют:
  SDK всегда передаёт `limit` и `page`.

### Fixed
- Фильтр договоров по клиентам и исполнителям приводил к 400: `ContractsFilter.Clients(ids)` и
  `Contractors(ids)` отправляли массив вместо объекта стороны договора. Теперь уходит
  `{"ids": [...]}`, сигнатуры прежние. Для отбора также по ИНН и ролям — новые
  `ClientsBy(*AdvertisersFilter)` и `ContractorsBy(*AdvertisersFilter)` (схема
  `ContractPartyFilter`).

## [1.5.1] — 2026-11-25

Синхронизация с публичным swagger 1.5.1 (включает изменения 1.5.0).

Изменения API:

- [2026-11-23](https://www.avito.ru/developers/api-catalog/ads/changelog#info/2026-11-23) — swagger 1.5.1, конверсии в статистике;
- [2026-11-16](https://www.avito.ru/developers/api-catalog/ads/changelog#info/2026-11-16) — swagger 1.5.0, единый лимит длины `name`.

### Added
- Конверсии в статистике кампании и групп: опция `WithConversions()` (тип `StatisticsOption`)
  у `Statistics.Campaign` и `Statistics.Groups`. В `StatsData` — `Conversions *Conversions`:
  `Contacts`, `Subscriptions` (`*ConversionData`, только click-in), `GoalHits`, `CPAKopeks`,
  `CR` (указатели: nil — значения нет, 0 — ноль), `GoalType` и `CustomGoal` (главная цель
  click-out кампании). Без опции запрос не меняется. У креативов `Conversions` всегда nil.
- Тип `ConversionGoalType` (`contacts`, `subscriptions`, `customGoal`); неизвестное значение
  сохраняется строкой.

### Changed
- `Statistics.Groups` и `Statistics.Creatives` проверяют число ID до запроса: от 1 до 5000,
  иначе `ErrValidation`. Раньше API отвечал на пустой список ошибкой 400; больше 5000 ID
  API теперь тоже отклоняет.
- У `Statistics.Campaign` и `Statistics.Groups` появился вариативный параметр. Вызовы не
  меняются; интерфейсы с точной сигнатурой этих методов нужно обновить.
- Лимит 99 символов у `name` кампаний, групп и креативов (swagger 1.5.0) методов SDK
  не касается: методов создания и изменения имени в SDK нет.

## [1.4.0] — 2026-11-13

Синхронизация с публичным swagger 1.4.0. С этой версии версия SDK равна версии
публичного API (swagger): `avito.Version == avito.APIVersion == "1.4.0"`.

Изменения API:

- [2026-10-20](https://www.avito.ru/developers/api-catalog/ads/changelog#info/2026-10-20) — swagger 1.4.0;
- [2026-10-19](https://www.avito.ru/developers/api-catalog/ads/changelog#info/2026-10-19);
- [2026-09-30](https://www.avito.ru/developers/api-catalog/ads/changelog#info/2026-09-30) — swagger 1.3.0;
- [2026-09-04](https://www.avito.ru/developers/api-catalog/ads/changelog#info/2026-09-04) — swagger 1.2.1;
- [2026-08-24](https://www.avito.ru/developers/api-catalog/ads/changelog#info/2026-08-24) — swagger 1.2.0;
- [2026-07-22](https://www.avito.ru/developers/api-catalog/ads/changelog#info/2026-07-22) — swagger 1.1.1;
- [2026-06-30](https://www.avito.ru/developers/api-catalog/ads/changelog#info/2026-06-30) — swagger 1.1.0;
- [2026-06-06](https://www.avito.ru/developers/api-catalog/ads/changelog#info/2026-06-06).

### Breaking
- `Campaign.Budget` теперь `*int64` (было `int64`), добавлено `Campaign.BudgetKopeks *int64`.
  Для кампаний с `budgetFrequency = mixed` API не возвращает сумму — поле равно `nil`;
  у кампании без бюджета приходит явный `0`. Раньше оба случая давали `0`.
- `SandboxAccountInput.LegalType` обязателен (как в swagger): без него
  `CreateSandboxAccount` возвращает ошибку `ErrValidation`, поле всегда уходит в теле
  запроса. `ActualAddress` стал необязательным (`omitempty`; без него API берёт `LegalAddress`).
- Пользовательский User-Agent теперь дополняется меткой SDK, а не заменяет её:
  `WithUserAgent("my-app/1.0")` → `my-app/1.0 avito-ads-sdk-go/1.4.0`. Если метка
  уже есть в значении, она не дублируется. Тот же заголовок уходит в запрос токена.
- `CampaignStatisticResult.Campaign` теперь типа `CampaignStatistic` (было `EntityStatistic`).
  Доступ к полям (`stats.Campaign.TotalData…`) не меняется; ломается только код, который
  явно присваивает значение переменной типа `EntityStatistic`.
- Изменения swagger, ломающие клиентов API (не код SDK): у периодичности бюджета группы
  удалено значение `weekly`; во входных данных группы `frequencyCount`/`frequencyPeriod`
  заменены на `frequencyRules`. Методов создания и изменения групп в SDK нет; в ответе
  `frequencyCount`/`frequencyPeriod` сохранены.

### Added
- Константы `avito.APIVersion` и `avito.Version`; метка User-Agent собирается из `Version`.
  `openapi.json` (swagger 1.4.0) в корне репозитория, проверка совпадения версий в CI.
- Суммы в копейках: `Balance.BalanceKopeks`, `Balance.BonusBalanceKopeks`,
  `StatsData.SpendKopeks`, `StatsData.SpendBonusKopeks`, `Group.BudgetKopeks`, `Group.PriceKopeks`.
- Кампания: `BudgetFrequency` (тип `CampaignBudgetFrequency`: `daily`, `entirePeriod`, `mixed`),
  `PerformanceAdditionalAgreementID *int64`.
- `StatusReasons []string` и `TopStatusReason string` у `Campaign`, `Group` и `Creative`.
- Статусы кампании: `CampaignStatusWillLaunchSoon`, `CampaignStatusPartiallyActive`,
  `CampaignStatusWillStopSoon`, `CampaignStatusPausing`, `CampaignStatusUnpausing`.
- Статусы креатива: `CreativeStatusWillLaunchSoon`, `CreativeStatusPausing`, `CreativeStatusUnpausing`.
- Группа: `FrequencyRules []FrequencyRule` (`Count`, `Period FrequencyPeriod`),
  `BudgetFrequency` (тип `BudgetFrequency`: `daily`, `entirePeriod`), а также `Actions`,
  `ActivitySchedule`, `AudienceType`, `Format`, `Pace`, `PeriodStartAt`, `PeriodEndAt`,
  `PeriodTimezone`, `PriceControl`, `ScheduleType`, `StartASAP`, `UserID`, `Targeting*IDs` (8 полей).
- Строковые типы перечислений с константами: `CampaignBudgetFrequency`, `BudgetFrequency`,
  `FrequencyPeriod`, `GroupFormat`, `AudienceType`, `Pace` (в swagger — `Paces`),
  `GroupPriceControl`, `ScheduleType`.
- Креатив: `KKTUFields []KKTUFieldValue`, `LandingID *int64`, `OriginURL`, `PreviewURL`, `UserID`.
- Договор: `IsAgentActingForPublisher *bool`, `IsCreativeReporter *bool`.
- `CreatedAccount.Warnings` — предупреждения песочницы; ответ 207 считается успехом.
- `IsConflict(err)` — ответ 409 у `ChangeBudget`/`ChangePrice`. Ошибка остаётся `*APIError`.
- Тип `CampaignStatistic` для статистики кампании (с `PaymentModel` и `CampaignType`).

### Changed
- Явная политика неизвестных значений: значения перечислений в ответах не проверяются и
  сохраняются как есть (новые статусы, коды причин, периодичность бюджета). Проверка
  допустимости — только на входе. Покрыто тестами.
- `AccountService.Get` делает один запрос: ответ всегда в обёртке `{"account": …}`; без неё
  возвращается ошибка (раньше уходил второй запрос).
- Фильтры `Statuses` кампаний и креативов принимают новые статусы (документация).

### Deprecated
- `Creative.LegalInfo` — устарело в API с 1.2.0, используйте `KKTUFields`.
- `Group.FrequencyCount`, `Group.FrequencyPeriod` — используйте `FrequencyRules`.
- `EntityStatistic.PaymentModel`, `EntityStatistic.CampaignType` — API не возвращает их для
  групп и креативов; для кампании используйте `CampaignStatistic`.

## [0.1.0] - Unreleased

### Added
- Первый релиз Go SDK для API Авито Реклама.
- Сервисы: аккаунт и баланс, дочерние аккаунты и переводы средств/бонусов,
  рекламодатели, договоры (с `ContractBuilder`), кампании, группы, креативы,
  статистика, пользователи.
- OAuth2 `client_credentials` с кэшированием и автоматическим обновлением токена.
- Окружения production и sandbox.
- Автоматические повторы при `429`/`5xx` и обновление токена при `401`.
- Типизированные модели и ошибки (`*APIError`, хелперы `Is*`, sentinel-ошибки
  `ErrConfiguration` и `ErrValidation`).
- Постраничная выборка с дженериками и обход всех страниц через `Iterate`.
- Функциональные опции конфигурации; `context.Context` во всех методах.
- Зависимости отсутствуют — только стандартная библиотека.
- Тесты на `net/http/httptest`; примеры в каталоге `examples`.
