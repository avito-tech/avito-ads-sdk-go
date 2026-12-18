package avito

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// listResource выполняет постраничный POST-запрос и разбирает типизированный результат.
//
// Ответ имеет форму {"total": N, "<itemsKey>": [ ... ]}. Если total или список
// не удаётся разобрать, возвращается ошибка разбора ответа (как в транспорте),
// а не пустая страница.
func listResource[T any](
	ctx context.Context,
	tr *transport,
	path, itemsKey string,
	req ListRequest,
) (PaginatedResult[T], error) {
	norm, err := req.normalize()
	if err != nil {
		return PaginatedResult[T]{}, err
	}
	var raw map[string]json.RawMessage
	balance, err := tr.do(ctx, "POST", path, norm.body(), &raw)
	if err != nil {
		return PaginatedResult[T]{}, err
	}
	var total int
	if err := decodeField(raw, "total", &total); err != nil {
		return PaginatedResult[T]{}, err
	}
	var items []T
	if err := decodeField(raw, itemsKey, &items); err != nil {
		return PaginatedResult[T]{}, err
	}
	return PaginatedResult[T]{
		Total:           total,
		Items:           items,
		Page:            norm.Page,
		Limit:           norm.Limit,
		APIPointBalance: balance,
	}, nil
}

// getPage выполняет постраничный GET-запрос списка, в ответе которого нет
// общего числа элементов (счётчики и цели). page и limit передаются в query
// вместе с extra.
//
// Ответ имеет форму {"<itemsKey>": [ ... ]}. Total в результате равен 0,
// HasNextPage сравнивает размер страницы с limit.
func getPage[T any](
	ctx context.Context,
	tr *transport,
	path, itemsKey string,
	extra url.Values,
	page, limit int,
) (PaginatedResult[T], error) {
	query := url.Values{}
	for k, v := range extra {
		query[k] = v
	}
	query.Set("page", strconv.Itoa(page))
	query.Set("limit", strconv.Itoa(limit))
	var raw map[string]json.RawMessage
	balance, err := tr.doQuery(ctx, "GET", path, query, nil, &raw)
	if err != nil {
		return PaginatedResult[T]{}, err
	}
	var items []T
	if err := decodeField(raw, itemsKey, &items); err != nil {
		return PaginatedResult[T]{}, err
	}
	return PaginatedResult[T]{
		Items:           items,
		Page:            page,
		Limit:           limit,
		APIPointBalance: balance,
		totalUnknown:    true,
	}, nil
}

// decodeField разбирает поле key ответа в out. Отсутствующее поле пропускается,
// поле с неожиданным содержимым даёт ошибку разбора ответа.
func decodeField(raw map[string]json.RawMessage, key string, out any) error {
	v, ok := raw[key]
	if !ok {
		return nil
	}
	if err := json.Unmarshal(v, out); err != nil {
		return decodeError(fmt.Errorf("поле %s: %w", key, err))
	}
	return nil
}

// Лимиты постраничной выборки.
const (
	// MaxLimit — максимальный размер страницы.
	MaxLimit = 100
	// DefaultLimit — размер страницы по умолчанию.
	DefaultLimit = 20
)

// ListRequest — параметры постраничного запроса.
type ListRequest struct {
	// Filter — словарь фильтра. Пустой (но не nil) сериализуется в JSON как {}.
	Filter map[string]any
	// Limit — размер страницы (1..100).
	Limit int
	// Page — номер страницы (>= 1).
	Page int
}

// normalize проверяет и нормализует параметры запроса.
//
// Важно: nil-фильтр заменяется пустым НЕ-nil словарём, иначе encoding/json
// сериализует его как null, а API требует объект {}.
func (r ListRequest) normalize() (ListRequest, error) {
	out := r
	if out.Limit == 0 {
		out.Limit = DefaultLimit
	}
	if out.Page == 0 {
		out.Page = 1
	}
	if out.Limit < 1 || out.Limit > MaxLimit {
		return out, validationErrorf("limit должен быть в диапазоне 1..%d, передано %d", MaxLimit, out.Limit)
	}
	if out.Page < 1 {
		return out, validationErrorf("page должен быть >= 1, передано %d", out.Page)
	}
	if out.Filter == nil {
		out.Filter = map[string]any{}
	}
	return out, nil
}

// body формирует тело запроса.
func (r ListRequest) body() map[string]any {
	filter := r.Filter
	if filter == nil {
		filter = map[string]any{}
	}
	return map[string]any{"filter": filter, "limit": r.Limit, "page": r.Page}
}

// PaginatedResult — результат одной страницы выборки.
type PaginatedResult[T any] struct {
	// Total — общее число элементов по всем страницам. Для счётчиков и целей
	// (CounterService) API его не возвращает — всегда 0.
	Total int `json:"total"`
	// Items — элементы текущей страницы.
	Items []T
	// Page — номер текущей страницы.
	Page int
	// Limit — размер страницы.
	Limit int
	// APIPointBalance — остаток лимита (Api-Point-Balance) или -1, если неизвестен.
	APIPointBalance int

	// totalUnknown — API не вернул общее число элементов (счётчики и цели).
	totalUnknown bool
}

// HasNextPage сообщает, есть ли ещё страницы.
//
// Для списков счётчиков и целей, где API не возвращает общее число, — true,
// если страница заполнена целиком (следующая может оказаться пустой).
func (p PaginatedResult[T]) HasNextPage() bool {
	if p.totalUnknown {
		return p.Limit > 0 && len(p.Items) == p.Limit
	}
	return p.Page*p.Limit < p.Total
}

// iterateAll перебирает все элементы по всем страницам, вызывая yield для каждого.
// Возврат yield == false останавливает обход. Ошибка загрузки страницы прерывает обход.
func iterateAll[T any](
	ctx context.Context,
	req ListRequest,
	loader func(ctx context.Context, req ListRequest) (PaginatedResult[T], error),
	yield func(T) bool,
) error {
	current, err := req.normalize()
	if err != nil {
		return err
	}
	for {
		page, err := loader(ctx, current)
		if err != nil {
			return err
		}
		if len(page.Items) == 0 {
			return nil
		}
		for _, item := range page.Items {
			if !yield(item) {
				return nil
			}
		}
		if !page.HasNextPage() {
			return nil
		}
		current.Page++
	}
}

// iterateFullPages перебирает элементы списка без общего числа элементов
// (счётчики и цели), начиная со страницы page: следующая страница
// запрашивается, пока текущая заполнена целиком (ровно limit элементов).
// Возврат yield == false останавливает обход. Ошибка загрузки страницы
// прерывает обход.
func iterateFullPages[T any](
	ctx context.Context,
	page, limit int,
	loader func(ctx context.Context, page, limit int) (PaginatedResult[T], error),
	yield func(T) bool,
) error {
	for {
		res, err := loader(ctx, page, limit)
		if err != nil {
			return err
		}
		for _, item := range res.Items {
			if !yield(item) {
				return nil
			}
		}
		if len(res.Items) != limit {
			return nil
		}
		page++
	}
}
