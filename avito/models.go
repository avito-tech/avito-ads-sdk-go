package avito

// Account — реквизиты рекламного аккаунта.
type Account struct {
	INN           string         `json:"inn"`
	ShortName     string         `json:"shortName"`
	LongName      string         `json:"longName"`
	OGRN          string         `json:"ogrn"`
	KPP           string         `json:"kpp"`
	LegalAddress  string         `json:"legalAddress"`
	ActualAddress string         `json:"actualAddress"`
	Contact       map[string]any `json:"contact"`
	Manager       map[string]any `json:"manager"`
}

// Balance — баланс аккаунта: целые рубли и точные суммы в копейках.
type Balance struct {
	// Balance — баланс в целых рублях, без копеек. Точная сумма — BalanceKopeks.
	Balance int64 `json:"balance"`
	// BalanceKopeks — баланс в копейках (полная сумма).
	BalanceKopeks int64 `json:"balanceKopeks"`
	// BonusBalance — бонусы в целых рублях, без копеек. Точная сумма — BonusBalanceKopeks.
	BonusBalance int64 `json:"bonusBalance"`
	// BonusBalanceKopeks — бонусы в копейках (полная сумма).
	BonusBalanceKopeks int64 `json:"bonusBalanceKopeks"`
}

// Advertiser — рекламодатель.
type Advertiser struct {
	ID            int64  `json:"id"`
	ShortName     string `json:"shortName"`
	LongName      string `json:"longName"`
	INN           string `json:"inn"`
	OGRN          string `json:"ogrn"`
	KPP           string `json:"kpp"`
	LegalAddress  string `json:"legalAddress"`
	ActualAddress string `json:"actualAddress"`
	LegalType     string `json:"legalType"`
	LegalRole     string `json:"legalRole"`
	AccountID     int64  `json:"accountId"`
}

// Contract — договор.
type Contract struct {
	ID          int64      `json:"id"`
	AccountID   int64      `json:"accountID"`
	Client      Advertiser `json:"client"`
	Contractor  Advertiser `json:"contractor"`
	Type        string     `json:"type"`
	Date        string     `json:"date"`
	Number      string     `json:"number"`
	Subject     string     `json:"subject"`
	Object      string     `json:"object"`
	CID         string     `json:"cid"`
	Description string     `json:"description"`
	ParentID    int64      `json:"parentId"`
	// IsAgentActingForPublisher и IsCreativeReporter — признаки договора
	// (nullable в API: nil, если значение не задано).
	IsAgentActingForPublisher *bool `json:"isAgentActingForPublisher"`
	IsCreativeReporter        *bool `json:"isCreativeReporter"`
}

// Campaign — рекламная кампания.
type Campaign struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// Status — статус кампании (константы CampaignStatus*). Неизвестное SDK
	// значение сохраняется как есть.
	Status string `json:"status"`
	// StatusReasons — все коды причин текущего статуса; пустой список, если
	// причин нет. Возможны новые коды.
	StatusReasons []string `json:"statusReasons"`
	// TopStatusReason — главная причина статуса; пустая строка, если не
	// определена (даже при непустом StatusReasons).
	TopStatusReason string `json:"topStatusReason"`
	// Budget — сумма бюджетов групп в целых рублях с НДС. nil, если сумма не
	// определена (BudgetFrequency == mixed); 0 — у кампании без бюджета.
	Budget *int64 `json:"budget"`
	// BudgetKopeks — точная сумма бюджетов групп в копейках с НДС; nil — как у Budget.
	BudgetKopeks *int64 `json:"budgetKopeks"`
	// BudgetFrequency — периодичность бюджета: daily, entirePeriod или mixed
	// (группы с разной периодичностью). Неизвестное значение сохраняется как есть.
	BudgetFrequency       CampaignBudgetFrequency `json:"budgetFrequency"`
	PaymentModel          string                  `json:"paymentModel"`
	CampaignType          string                  `json:"campaignType"`
	StartDate             string                  `json:"startDate"`
	EndDate               string                  `json:"endDate"`
	UserID                int64                   `json:"userId"`
	AccountID             int64                   `json:"accountId"`
	AdvertiserID          int64                   `json:"advertiserId"`
	ContractID            int64                   `json:"contractId"`
	ManagerID             int64                   `json:"managerID"`
	AdditionalAgreementID int64                   `json:"additionalAgreementID"`
	// PerformanceAdditionalAgreementID — ID доп. соглашения к исполнительскому
	// договору (nil, если его нет).
	PerformanceAdditionalAgreementID *int64 `json:"performanceAdditionalAgreementID"`
	CreatedAt                        string `json:"createdAt"`
	UpdatedAt                        string `json:"updatedAt"`
	// CampaignStrategy — стратегия кампании (константы CampaignStrategy*).
	// Неизвестное SDK значение сохраняется как есть; пусто, если API не вернул.
	CampaignStrategy CampaignStrategy `json:"campaignStrategy"`
	// Goals — сохранённые цели кампании; nil, если цели не заданы.
	Goals *CampaignGoals `json:"goals"`
	// Landing — посадочная страница кампании; nil, если её нет.
	Landing *Landing `json:"landing"`
}

// CampaignGoals — сохранённые цели кампании.
type CampaignGoals struct {
	// ClickIn — типы целевых действий на Авито (строки, как в API).
	ClickIn []string `json:"clickIn"`
	// ClickOut — ID целей счётчика на сайте.
	ClickOut []int64 `json:"clickOut"`
}

// Landing — посадочная страница кампании или креатива.
type Landing struct {
	// ID — ID посадочной страницы.
	ID int64 `json:"id"`
	// AccountID — ID аккаунта, которому принадлежит страница.
	AccountID int64 `json:"accountId"`
	// Link — готовая актуальная ссылка для перехода на посадочную страницу.
	Link string `json:"link"`
	// Status — статус посадочной страницы (строка, как в API).
	Status string `json:"status"`
	// TargetType — тип цели посадочной страницы (константы LandingTargetType*).
	// Неизвестное SDK значение сохраняется как есть.
	TargetType LandingTargetType `json:"targetType"`
	// CounterID — ID счётчика; nil, если не задан.
	CounterID *int64 `json:"counterId"`
	// ResolvedURL — итоговый адрес страницы; пусто, если API его не вернул.
	ResolvedURL string `json:"resolvedUrl"`
	// InheritsParentLanding — страница креатива наследует страницу кампании.
	// При false API может не возвращать поле.
	InheritsParentLanding bool `json:"inheritsParentLanding"`
}

// Group — группа объявлений.
type Group struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	AccountID  int64  `json:"accountID"`
	CampaignID int64  `json:"campaignID"`
	UserID     int64  `json:"userID"`
	// Status — статус группы (константы GroupStatus*). Неизвестное SDK
	// значение сохраняется как есть.
	Status string `json:"status"`
	// StatusReasons — все коды причин текущего статуса; пустой список, если
	// причин нет. Возможны новые коды.
	StatusReasons []string `json:"statusReasons"`
	// TopStatusReason — главная причина статуса; пустая строка, если не определена.
	TopStatusReason string `json:"topStatusReason"`
	// Actions — доступные действия с группой.
	Actions []string `json:"actions"`
	// Budget — бюджет группы в рублях с НДС.
	Budget int64 `json:"budget"`
	// BudgetKopeks — бюджет группы в копейках с НДС.
	BudgetKopeks int64 `json:"budgetKopeks"`
	// BudgetFrequency — периодичность бюджета: daily или entirePeriod.
	BudgetFrequency BudgetFrequency `json:"budgetFrequency"`
	// Price — ставка в рублях с НДС.
	Price int64 `json:"price"`
	// PriceKopeks — ставка в копейках с НДС.
	PriceKopeks  int64             `json:"priceKopeks"`
	PriceControl GroupPriceControl `json:"priceControl"`
	// Bidding — сохранённая настройка ставки группы; nil, если API её не вернул.
	Bidding      *GroupBidding `json:"bidding"`
	Pace         Pace          `json:"pace"`
	PaymentModel string        `json:"paymentModel"`
	CampaignType string        `json:"campaignType"`
	Format       GroupFormat   `json:"format"`
	AudienceType AudienceType  `json:"audienceType"`
	// FrequencyRules — правила частотного ограничения показов.
	FrequencyRules []FrequencyRule `json:"frequencyRules"`
	// FrequencyCount — частота показов первого правила.
	//
	// Deprecated: используйте FrequencyRules. Поле сохранено в ответе API для
	// совместимости и соответствует первому правилу.
	FrequencyCount int64 `json:"frequencyCount"`
	// FrequencyPeriod — период первого правила.
	//
	// Deprecated: используйте FrequencyRules.
	FrequencyPeriod FrequencyPeriod `json:"frequencyPeriod"`
	// StartASAP — запускать как можно скорее.
	StartASAP bool `json:"startASAP"`
	// PeriodStartAt и PeriodEndAt — границы периода показов (RFC 3339; пусто, если не заданы).
	PeriodStartAt  string `json:"periodStartAt"`
	PeriodEndAt    string `json:"periodEndAt"`
	PeriodTimezone string `json:"periodTimezone"`
	// ScheduleType — тип расписания; при custom часы показов — в ActivitySchedule.
	ScheduleType     ScheduleType      `json:"scheduleType"`
	ActivitySchedule *ActivitySchedule `json:"activitySchedule"`

	TargetingAgeIDs          []int64  `json:"targetingAgeIDs"`
	TargetingAudienceIDs     []string `json:"targetingAudienceIDs"`
	TargetingFamilyStatusIDs []int64  `json:"targetingFamilyStatusIDs"`
	TargetingGenderIDs       []int64  `json:"targetingGenderIDs"`
	TargetingIncomeIDs       []int64  `json:"targetingIncomeIDs"`
	TargetingInterestIDs     []string `json:"targetingInterestIDs"`
	TargetingLocationIDs     []int64  `json:"targetingLocationIDs"`
	TargetingParentStatusIDs []int64  `json:"targetingParentStatusIDs"`

	AdvertiserID int64  `json:"advertiserID"`
	ManagerID    int64  `json:"managerID"`
	HaveCreative bool   `json:"haveCreative"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

// GroupBidding — настройка ставки группы.
type GroupBidding struct {
	// Mode — режим ставки: manual или autoBid (константы GroupBiddingMode*).
	// Неизвестное SDK значение сохраняется как есть.
	Mode GroupBiddingMode `json:"mode"`
	// AutoBidMode — режим автоставки при Mode == autoBid: minBid или maxBid
	// (константы GroupAutoBidMode*); пусто, если не задан.
	AutoBidMode GroupAutoBidMode `json:"autoBidMode"`
	// Price — сохранённая ставка или верхняя граница автоставки в рублях с НДС,
	// с копейками (например, 25.5). nil — значения нет (для minBid не
	// возвращается); 0 — значение известно и равно нулю.
	Price *float64 `json:"price"`
}

// FrequencyRule — правило частотного ограничения: не более Count показов за Period.
type FrequencyRule struct {
	Count  int64           `json:"count"`
	Period FrequencyPeriod `json:"period"`
}

// ActivitySchedule — расписание показов по дням недели: часы (0–23), в которые
// группа активна.
type ActivitySchedule struct {
	Monday    []int `json:"monday"`
	Tuesday   []int `json:"tuesday"`
	Wednesday []int `json:"wednesday"`
	Thursday  []int `json:"thursday"`
	Friday    []int `json:"friday"`
	Saturday  []int `json:"saturday"`
	Sunday    []int `json:"sunday"`
}

// Creative — креатив.
type Creative struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	ButtonText  string `json:"buttonText"`
	// Link — целевая ссылка креатива.
	Link string `json:"link"`
	// OriginURL — оригинальная ссылка для аналитики.
	//
	// Deprecated: устарело в API с версии 1.6.0, ссылка креатива — в Link.
	// Поле сохранено для совместимости.
	OriginURL string `json:"originUrl"`
	// PreviewURL — ссылка на предпросмотр креатива.
	PreviewURL string `json:"previewUrl"`
	// LandingID — ID посадочной страницы (nil, если её нет).
	LandingID *int64 `json:"landingID"`
	// Status — статус креатива (константы CreativeStatus*). Неизвестное SDK
	// значение сохраняется как есть.
	Status string `json:"status"`
	// StatusReasons — все коды причин текущего статуса; пустой список, если
	// причин нет. Возможны новые коды.
	StatusReasons []string `json:"statusReasons"`
	// TopStatusReason — главная причина статуса; пустая строка, если не определена.
	TopStatusReason string `json:"topStatusReason"`
	GroupID         int64  `json:"groupID"`
	CampaignID      int64  `json:"campaignID"`
	AccountID       int64  `json:"accountID"`
	AdvertiserID    int64  `json:"advertiserID"`
	ManagerID       int64  `json:"managerID"`
	UserID          int64  `json:"userID"`
	PaymentModel    string `json:"paymentModel"`
	CampaignType    string `json:"campaignType"`
	// KKTUFields — заполненные поля динамической формы ККТУ.
	KKTUFields []KKTUFieldValue `json:"kktuFields"`
	// KKTUFieldValues — сохранённые значения полей ККТУ: ключ — ID поля,
	// значение — строка (пустые строки и CSV документов сохраняются). Без
	// сформированной юридической информации и полей типа info. nil, если API
	// не вернул поле. Прежнее представление — KKTUFields.
	KKTUFieldValues map[string]string `json:"kktuFieldValues"`
	// Landing — посадочная страница креатива; nil, если её нет.
	Landing *Landing `json:"landing"`
	// LegalInfo — юридическая информация креатива.
	//
	// Deprecated: устарело в API с версии 1.2.0, данные ККТУ — в KKTUFields.
	// Поле сохранено для совместимости.
	LegalInfo map[string]any `json:"legalInfo"`
}

// KKTUFieldValue — заполненное поле динамической формы ККТУ.
type KKTUFieldValue struct {
	// Key — внутренний ключ поля.
	Key string `json:"key"`
	// Value — значение поля, приведённое к строке.
	Value string `json:"value"`
}

// User — пользователь аккаунта.
type User struct {
	ID          int64  `json:"id"`
	Role        string `json:"role"`
	HasLoggedIn bool   `json:"hasLoggedIn"`
}

// ChildAccount — дочерний аккаунт (данные аккаунта вложены в поле account).
type ChildAccount struct {
	Account struct {
		ID        int64  `json:"id"`
		ShortName string `json:"shortName"`
	} `json:"account"`
	Contract map[string]any `json:"contract"`
	Balance  *Balance       `json:"balance"`
}

// CreatedContract — результат создания договора.
type CreatedContract struct {
	ID int64 `json:"id"`
}

// CreatedAdvertiser — результат создания рекламодателя.
type CreatedAdvertiser struct {
	ID int64 `json:"id"`
}

// CreatedAccount — результат создания тестового аккаунта (песочница).
type CreatedAccount struct {
	AccountID int64 `json:"accountID"`
	// Warnings — предупреждения о частично невыполненных операциях подготовки
	// песочницы (ответ 207). Пустой список — аккаунт подготовлен полностью.
	Warnings []string `json:"warnings"`
}

// CreatedChildAccount — результат создания дочернего аккаунта.
type CreatedChildAccount struct {
	AccountID    int64  `json:"accountID"`
	ClientKey    string `json:"clientKey"`
	ClientSecret string `json:"clientSecret"`
}

// StatsData — точка статистики (за день или агрегированная).
type StatsData struct {
	Timestamp  string  `json:"timestamp"`
	Views      int64   `json:"views"`
	Clicks     int64   `json:"clicks"`
	CTR        float64 `json:"ctr"`
	Spend      int64   `json:"spend"`
	SpendBonus int64   `json:"spendBonus"`
	// SpendKopeks и SpendBonusKopeks — потрачено денег и бонусов в копейках.
	SpendKopeks      int64   `json:"spendKopeks"`
	SpendBonusKopeks int64   `json:"spendBonusKopeks"`
	CPM              float64 `json:"cpm"`
	CPC              float64 `json:"cpc"`
	VideoViews25     int64   `json:"videoViews25"`
	VideoViews50     int64   `json:"videoViews50"`
	VideoViews75     int64   `json:"videoViews75"`
	VideoViews100    int64   `json:"videoViews100"`
	Q25              float64 `json:"q25"`
	Q50              float64 `json:"q50"`
	Q75              float64 `json:"q75"`
	VTR              float64 `json:"vtr"`
	// Conversions — конверсии за день или за период. nil, если конверсии не запрошены
	// (опция WithConversions) или данных нет. В статистике креативов всегда nil.
	Conversions *Conversions `json:"conversions"`
}

// Conversions — конверсии кампании или группы. Поле равно nil (GoalType — ""), если API
// не вернул значение; ноль означает, что значение известно и равно нулю.
type Conversions struct {
	// Contacts и Subscriptions — контакты и подписки; только для click-in кампаний.
	Contacts      *ConversionData `json:"contacts"`
	Subscriptions *ConversionData `json:"subscriptions"`
	// GoalHits — количество событий главной цели click-out кампании.
	GoalHits *int64 `json:"goalHits"`
	// CPAKopeks — стоимость целевого действия в копейках.
	CPAKopeks *int64 `json:"cpaKopeks"`
	// GoalType — целевое действие, по которому рассчитаны CPAKopeks и CR.
	GoalType ConversionGoalType `json:"goalType"`
	// CustomGoal — главная цель click-out кампании.
	CustomGoal *CustomGoal `json:"customGoal"`
	// CR — отношение целевых событий к кликам (0.05 = 5%).
	CR *float64 `json:"cr"`
}

// ConversionData — количество конверсий одного типа с разбивкой по платформам.
type ConversionData struct {
	TotalCount   int64   `json:"totalCount"`
	WebCount     int64   `json:"webCount"`
	MavCount     int64   `json:"mavCount"`
	AndroidCount int64   `json:"androidCount"`
	IOSCount     int64   `json:"iosCount"`
	CR           float64 `json:"cr"`
}

// CustomGoal — главная цель click-out кампании.
type CustomGoal struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// EntityStatistic — статистика по группе или креативу.
type EntityStatistic struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// GroupID — ID группы; заполняется только в статистике креативов.
	GroupID int64 `json:"groupId"`
	// PaymentModel не возвращается API для групп и креативов.
	//
	// Deprecated: модель оплаты есть только в статистике кампании — CampaignStatistic.PaymentModel.
	PaymentModel string `json:"paymentModel"`
	// CampaignType не возвращается API для групп и креативов.
	//
	// Deprecated: тип кампании есть только в статистике кампании — CampaignStatistic.CampaignType.
	CampaignType string      `json:"campaignType"`
	Data         []StatsData `json:"data"`
	TotalData    StatsData   `json:"totalData"`
}

// CampaignStatistic — статистика по кампании.
type CampaignStatistic struct {
	ID           int64       `json:"id"`
	Name         string      `json:"name"`
	PaymentModel string      `json:"paymentModel"`
	CampaignType string      `json:"campaignType"`
	Data         []StatsData `json:"data"`
	TotalData    StatsData   `json:"totalData"`
}

// CampaignStatisticResult — статистика по кампании со сводками по группам и креативам.
type CampaignStatisticResult struct {
	Campaign  CampaignStatistic `json:"campaign"`
	Groups    []EntityStatistic `json:"groups"`
	Creatives []EntityStatistic `json:"creatives"`
}

// EntityTree — дерево кампаний, групп и креативов аккаунта (Account.GetEntityTree).
// Списки Campaigns, Groups и Creatives не бывают nil: если сущностей нет —
// пустой список.
type EntityTree struct {
	Campaigns []CampaignTreeNode `json:"campaigns"`
}

// CampaignTreeNode — кампания в дереве с вложенными группами.
type CampaignTreeNode struct {
	ID     int64           `json:"id"`
	Name   string          `json:"name"`
	Groups []GroupTreeNode `json:"groups"`
}

// GroupTreeNode — группа в дереве с вложенными креативами.
type GroupTreeNode struct {
	ID        int64              `json:"id"`
	Name      string             `json:"name"`
	Creatives []CreativeTreeNode `json:"creatives"`
}

// CreativeTreeNode — креатив в дереве.
type CreativeTreeNode struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// normalize заменяет отсутствующие списки пустыми: API может не вернуть
// groups и creatives.
func (t *EntityTree) normalize() {
	if t.Campaigns == nil {
		t.Campaigns = []CampaignTreeNode{}
	}
	for i := range t.Campaigns {
		c := &t.Campaigns[i]
		if c.Groups == nil {
			c.Groups = []GroupTreeNode{}
		}
		for j := range c.Groups {
			if c.Groups[j].Creatives == nil {
				c.Groups[j].Creatives = []CreativeTreeNode{}
			}
		}
	}
}

// Counter — счётчик сайта (Counters.List).
//
// Даты — строки в формате RFC3339, как их вернул API. Поля-указатели равны
// nil, если API вернул null.
type Counter struct {
	// ID — ID счётчика.
	ID int64 `json:"id"`
	// AccountID — ID аккаунта, которому принадлежит счётчик.
	AccountID int64 `json:"accountID"`
	// Name — имя счётчика.
	Name string `json:"name"`
	// MainDomain — основной домен сайта.
	MainDomain string `json:"mainDomain"`
	// Domains — домены сайта.
	Domains []string `json:"domains"`
	// Status — статус поступления событий (константы CounterStatus*).
	// Неизвестное SDK значение сохраняется как есть.
	Status CounterStatus `json:"status"`
	// CreatedAt — дата и время создания счётчика.
	CreatedAt string `json:"createdAt"`
	// LastEventAt — дата и время последнего полученного события; nil, если
	// событий не было.
	LastEventAt *string `json:"lastEventAt"`
	// Favicon — иконка сайта в формате data URI. Приходит только при
	// CounterListRequest.WithFavicon и если иконка доступна, иначе nil.
	Favicon *string `json:"favicon"`
	// EcomEnabled — сбор событий электронной торговли; nil, если API не
	// вернул значение.
	EcomEnabled *bool `json:"ecomEnabled"`
	// DataLayerName — имя слоя данных; nil — используется имя по умолчанию.
	DataLayerName *string `json:"dataLayerName"`
}

// CounterGoal — цель счётчика (Counters.ListGoals).
type CounterGoal struct {
	// ID — ID цели.
	ID int64 `json:"id"`
	// CounterID — ID счётчика, которому принадлежит цель.
	CounterID int64 `json:"counterID"`
	// Name — название цели.
	Name string `json:"name"`
	// TargetType — тип цели (константы CounterGoalTargetType*); "unknown" —
	// тип неизвестен API. Неизвестное SDK значение сохраняется как есть.
	TargetType CounterGoalTargetType `json:"targetType"`
	// Status — статус цели (константы CounterGoalStatus*). Неизвестное SDK
	// значение сохраняется как есть.
	Status CounterGoalStatus `json:"status"`
	// LastEventAt — дата последнего события в формате RFC3339; nil, если
	// событий не было.
	LastEventAt *string `json:"lastEventAt"`
	// OccurrenceCondition — условие срабатывания цели; nil, если API его не
	// вернул.
	OccurrenceCondition *CounterGoalCondition `json:"occurrenceCondition"`
}

// CounterGoalCondition — условие срабатывания цели счётчика.
//
// В ответе API поля равны nil, если значение не задано. При создании цели
// (CreateGoalRequest) удобнее собирать условие конструкторами
// PageViewCondition, JSEventCondition и VisitCondition; заполнить поля вручную
// тоже можно — в запрос попадут только поля, отличные от nil.
//
// Варианты условия при создании цели:
//
//	просмотр страницы — OccurrenceType pageView, обязателен WatchPageURL;
//	JS-событие        — OccurrenceType jsGoal, обязателен GoalName;
//	визит             — OccurrenceType visit, без дополнительных полей.
//
// Без OccurrenceType API определяет событие по WatchPageURL или GoalName.
// EcomEventName бывает только в ответе: цели электронной торговли создаются
// автоматически.
type CounterGoalCondition struct {
	// OccurrenceType — тип события (константы CounterGoalOccurrenceType*).
	// Неизвестное SDK значение сохраняется как есть.
	OccurrenceType *CounterGoalOccurrenceType `json:"occurrenceType,omitempty"`
	// WatchPageURL — маска адреса страницы для pageView, от 1 до 3000 символов.
	WatchPageURL *string `json:"watchPageUrl,omitempty"`
	// GoalName — имя JS-события для jsGoal, от 1 до 100 символов.
	GoalName *string `json:"goalName,omitempty"`
	// EcomEventName — тип события электронной торговли для ecom.
	EcomEventName *string `json:"ecomEventName,omitempty"`
}

// isEmpty сообщает, что в условии не задано ни одно поле.
func (c CounterGoalCondition) isEmpty() bool {
	return c.OccurrenceType == nil && c.WatchPageURL == nil && c.GoalName == nil && c.EcomEventName == nil
}

// PageViewCondition — условие «просмотр страницы»: цель срабатывает на
// страницах, адрес которых подходит под маску urlMask (от 1 до 3000 символов).
func PageViewCondition(urlMask string) CounterGoalCondition {
	return CounterGoalCondition{
		OccurrenceType: Ptr(CounterGoalOccurrenceTypePageView),
		WatchPageURL:   Ptr(urlMask),
	}
}

// JSEventCondition — условие «JS-событие»: цель срабатывает на JS-событие с
// именем goalName (от 1 до 100 символов).
func JSEventCondition(goalName string) CounterGoalCondition {
	return CounterGoalCondition{
		OccurrenceType: Ptr(CounterGoalOccurrenceTypeJSGoal),
		GoalName:       Ptr(goalName),
	}
}

// VisitCondition — условие «визит». Цель «Визит» создаётся вместе со
// счётчиком автоматически.
func VisitCondition() CounterGoalCondition {
	return CounterGoalCondition{OccurrenceType: Ptr(CounterGoalOccurrenceTypeVisit)}
}

// Ptr возвращает указатель на копию v. Удобен для необязательных полей
// запросов: avito.Ptr("Новое имя"), avito.Ptr(false).
func Ptr[T any](v T) *T { return &v }
