package avito

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// Лимиты постраничной выборки счётчиков и целей. Отличаются от общих
// MaxLimit и DefaultLimit остальных списков.
const (
	// CounterMaxLimit — максимальный размер страницы списков счётчиков и целей.
	CounterMaxLimit = 200
	// CounterDefaultLimit — размер страницы списков счётчиков и целей по
	// умолчанию, как в API. Iterate и IterateGoals по умолчанию запрашивают
	// страницы по CounterMaxLimit.
	CounterDefaultLimit = 100
)

// CounterService — счётчики сайтов и цели счётчиков.
//
// Лимит API — 10 запросов в минуту на каждый метод (у остальных методов API —
// 500). При превышении API отвечает 429, и SDK повторяет запрос после паузы
// (Retry-After или экспоненциальная задержка от WithRetryBaseWait) в пределах
// WithMaxRetries; если попытки кончились, возвращается ошибка, для которой
// IsRateLimit(err) == true.
type CounterService struct{ baseService }

// CounterListRequest — параметры запроса списка счётчиков.
type CounterListRequest struct {
	// Page — номер страницы (>= 1); 0 — первая страница.
	Page int
	// Limit — размер страницы (1..200); 0 — CounterDefaultLimit (100), в
	// Iterate — CounterMaxLimit (200).
	Limit int
	// WithFavicon — вернуть иконки сайтов в Counter.Favicon. false — параметр
	// не передаётся (API не возвращает иконки).
	WithFavicon bool
}

// GoalListRequest — параметры запроса списка целей счётчика.
type GoalListRequest struct {
	// Page — номер страницы (>= 1); 0 — первая страница.
	Page int
	// Limit — размер страницы (1..200); 0 — CounterDefaultLimit (100), в
	// IterateGoals — CounterMaxLimit (200).
	Limit int
}

// CreateCounterRequest — параметры создания счётчика.
type CreateCounterRequest struct {
	// MainDomain — основной домен сайта с протоколом http или https, до 100
	// символов. Обязателен. Формат и длину проверяет API.
	MainDomain string `json:"mainDomain"`
	// Name — имя счётчика, до 100 символов. nil — не передаётся: API
	// использует заголовок сайта или домен.
	Name *string `json:"name,omitempty"`
}

// UpdateCounterRequest — изменение настроек счётчика. Передаются только
// поля, отличные от nil; должно быть задано хотя бы одно.
type UpdateCounterRequest struct {
	// Name — новое имя счётчика, до 100 символов.
	Name *string `json:"name,omitempty"`
	// EcomEnabled — сбор событий электронной торговли (false тоже передаётся).
	EcomEnabled *bool `json:"ecomEnabled,omitempty"`
	// DataLayerName — имя слоя данных, до 100 символов. Вернуть имя по
	// умолчанию (сбросить в null) через API нельзя.
	DataLayerName *string `json:"dataLayerName,omitempty"`
}

// CreateGoalRequest — параметры создания цели счётчика. Все поля обязательны.
type CreateGoalRequest struct {
	// Name — название цели, от 1 до 100 символов.
	Name string `json:"name"`
	// TargetType — тип цели: константа CounterGoalTargetType* или другое
	// значение, которое принимает API.
	TargetType CounterGoalTargetType `json:"targetType"`
	// OccurrenceCondition — условие срабатывания: PageViewCondition,
	// JSEventCondition, VisitCondition или поля CounterGoalCondition вручную.
	OccurrenceCondition CounterGoalCondition `json:"occurrenceCondition"`
}

// UpdateGoalRequest — изменение цели счётчика. Передаются только поля,
// отличные от nil; должно быть задано хотя бы одно. Условие срабатывания
// изменить нельзя.
type UpdateGoalRequest struct {
	// Name — новое название цели.
	Name *string `json:"name,omitempty"`
	// TargetType — новый тип цели.
	TargetType *CounterGoalTargetType `json:"targetType,omitempty"`
}

// createdIDResponse — ответ методов создания счётчика и цели.
type createdIDResponse struct {
	CreatedID int64 `json:"createdID"`
}

// List возвращает страницу счётчиков аккаунта.
//
// API не возвращает общее число счётчиков: Total в результате всегда 0, а
// HasNextPage сообщает, заполнена ли страница целиком (следующая может
// оказаться пустой). Иконки сайтов — при req.WithFavicon.
//
// Право ключа: counter.read. Лимит — 10 запросов в минуту.
//
// GET v1/account/{accountID}/pixel/counters
func (s *CounterService) List(ctx context.Context, req CounterListRequest) (PaginatedResult[Counter], error) {
	page, limit, err := normalizeCounterPage(req.Page, req.Limit, CounterDefaultLimit)
	if err != nil {
		return PaginatedResult[Counter]{}, err
	}
	return s.listCounters(ctx, page, limit, req.WithFavicon)
}

// Iterate перебирает все счётчики аккаунта по страницам, вызывая yield для
// каждого. Возврат yield == false останавливает обход.
//
// Следующая страница запрашивается, пока предыдущая заполнена целиком.
// Без req.Limit страницы запрашиваются по CounterMaxLimit (200): у метода
// лимит 10 запросов в минуту, и при большом числе страниц SDK будет ждать
// после ответов 429.
//
// Право ключа: counter.read.
func (s *CounterService) Iterate(ctx context.Context, req CounterListRequest, yield func(Counter) bool) error {
	page, limit, err := normalizeCounterPage(req.Page, req.Limit, CounterMaxLimit)
	if err != nil {
		return err
	}
	return iterateFullPages(ctx, page, limit, func(ctx context.Context, page, limit int) (PaginatedResult[Counter], error) {
		return s.listCounters(ctx, page, limit, req.WithFavicon)
	}, yield)
}

func (s *CounterService) listCounters(ctx context.Context, page, limit int, withFavicon bool) (PaginatedResult[Counter], error) {
	query := url.Values{}
	if withFavicon {
		query.Set("withFavicon", "true")
	}
	return getPage[Counter](ctx, s.tr, s.accountPath("pixel/counters"), "counters", query, page, limit)
}

// Create создаёт счётчик для сайта и возвращает его ID. Вместе со счётчиком
// создаётся цель «Визит».
//
// MainDomain обязателен (с протоколом http или https, до 100 символов); Name
// необязательно — без него API возьмёт заголовок сайта или домен. Формат и
// длину полей проверяет API (ошибка IsBadRequest).
//
// Право ключа: counter.write. Лимит — 10 запросов в минуту.
//
// POST v1/account/{accountID}/pixel/counters
func (s *CounterService) Create(ctx context.Context, req CreateCounterRequest) (int64, error) {
	if strings.TrimSpace(req.MainDomain) == "" {
		return 0, validationErrorf("для создания счётчика необходимо передать mainDomain")
	}
	var out createdIDResponse
	if _, err := s.tr.do(ctx, "POST", s.accountPath("pixel/counters"), req, &out); err != nil {
		return 0, err
	}
	return out.CreatedID, nil
}

// Update изменяет имя счётчика, сбор событий электронной торговли или имя
// слоя данных. Передаются только заданные поля (не nil); если не задано ни
// одно, возвращается ошибка валидации без запроса к API. DataLayerName нельзя
// вернуть к имени по умолчанию.
//
// Право ключа: counter.write. Лимит — 10 запросов в минуту.
//
// PATCH v1/account/{accountID}/pixel/counters/{counterID}
func (s *CounterService) Update(ctx context.Context, counterID int64, req UpdateCounterRequest) error {
	if req.Name == nil && req.EcomEnabled == nil && req.DataLayerName == nil {
		return validationErrorf("для изменения счётчика задайте хотя бы одно поле: name, ecomEnabled или dataLayerName")
	}
	path := s.accountPath(fmt.Sprintf("pixel/counters/%d", counterID))
	_, err := s.tr.do(ctx, "PATCH", path, req, nil)
	return err
}

// ListGoals возвращает страницу целей счётчика с условиями срабатывания и
// датой последнего события.
//
// API не возвращает общее число целей: Total в результате всегда 0, а
// HasNextPage сообщает, заполнена ли страница целиком.
//
// Право ключа: counter.read. Лимит — 10 запросов в минуту.
//
// GET v1/account/{accountID}/pixel/counters/{counterID}/goals
func (s *CounterService) ListGoals(ctx context.Context, counterID int64, req GoalListRequest) (PaginatedResult[CounterGoal], error) {
	page, limit, err := normalizeCounterPage(req.Page, req.Limit, CounterDefaultLimit)
	if err != nil {
		return PaginatedResult[CounterGoal]{}, err
	}
	return s.listGoals(ctx, counterID, page, limit)
}

// IterateGoals перебирает все цели счётчика по страницам, вызывая yield для
// каждой. Возврат yield == false останавливает обход.
//
// Следующая страница запрашивается, пока предыдущая заполнена целиком.
// Без req.Limit страницы запрашиваются по CounterMaxLimit (200): у метода
// лимит 10 запросов в минуту, и при большом числе страниц SDK будет ждать
// после ответов 429.
//
// Право ключа: counter.read.
func (s *CounterService) IterateGoals(ctx context.Context, counterID int64, req GoalListRequest, yield func(CounterGoal) bool) error {
	page, limit, err := normalizeCounterPage(req.Page, req.Limit, CounterMaxLimit)
	if err != nil {
		return err
	}
	return iterateFullPages(ctx, page, limit, func(ctx context.Context, page, limit int) (PaginatedResult[CounterGoal], error) {
		return s.listGoals(ctx, counterID, page, limit)
	}, yield)
}

func (s *CounterService) listGoals(ctx context.Context, counterID int64, page, limit int) (PaginatedResult[CounterGoal], error) {
	path := s.accountPath(fmt.Sprintf("pixel/counters/%d/goals", counterID))
	return getPage[CounterGoal](ctx, s.tr, path, "goals", url.Values{}, page, limit)
}

// CreateGoal создаёт цель счётчика и возвращает её ID.
//
// Условие срабатывания — PageViewCondition (просмотр страницы),
// JSEventCondition (JS-событие) или VisitCondition (визит); SDK передаёт
// типы pageView, jsGoal и visit. Цель «Визит» уже создаётся вместе со
// счётчиком, цели электронной торговли API создаёт автоматически при
// получении событий. Name, TargetType и условие обязательны: если что-то не
// задано, возвращается ошибка валидации без запроса к API. Длину и значения
// полей проверяет API.
//
// Право ключа: counter.write. Лимит — 10 запросов в минуту.
//
// POST v1/account/{accountID}/pixel/counters/{counterID}/goals
func (s *CounterService) CreateGoal(ctx context.Context, counterID int64, req CreateGoalRequest) (int64, error) {
	if strings.TrimSpace(req.Name) == "" {
		return 0, validationErrorf("для создания цели необходимо передать name")
	}
	if req.TargetType == "" {
		return 0, validationErrorf("для создания цели необходимо передать targetType")
	}
	if req.OccurrenceCondition.isEmpty() {
		return 0, validationErrorf("для создания цели необходимо передать occurrenceCondition")
	}
	path := s.accountPath(fmt.Sprintf("pixel/counters/%d/goals", counterID))
	var out createdIDResponse
	if _, err := s.tr.do(ctx, "POST", path, req, &out); err != nil {
		return 0, err
	}
	return out.CreatedID, nil
}

// UpdateGoal изменяет название или тип цели счётчика. Передаются только
// заданные поля (не nil); если не задано ни одно, возвращается ошибка
// валидации без запроса к API. Условие срабатывания не меняется.
//
// Право ключа: counter.write. Лимит — 10 запросов в минуту.
//
// PATCH v1/account/{accountID}/pixel/counters/{counterID}/goals/{goalID}
func (s *CounterService) UpdateGoal(ctx context.Context, counterID, goalID int64, req UpdateGoalRequest) error {
	if req.Name == nil && req.TargetType == nil {
		return validationErrorf("для изменения цели задайте хотя бы одно поле: name или targetType")
	}
	path := s.accountPath(fmt.Sprintf("pixel/counters/%d/goals/%d", counterID, goalID))
	_, err := s.tr.do(ctx, "PATCH", path, req, nil)
	return err
}

// normalizeCounterPage подставляет значения по умолчанию и проверяет границы
// page и limit списков счётчиков и целей.
func normalizeCounterPage(page, limit, defaultLimit int) (int, int, error) {
	if limit == 0 {
		limit = defaultLimit
	}
	if page == 0 {
		page = 1
	}
	if limit < 1 || limit > CounterMaxLimit {
		return 0, 0, validationErrorf("limit должен быть в диапазоне 1..%d, передано %d", CounterMaxLimit, limit)
	}
	if page < 1 {
		return 0, 0, validationErrorf("page должен быть >= 1, передано %d", page)
	}
	return page, limit, nil
}
