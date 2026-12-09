package avito

import (
	"context"
	"errors"
	"net/url"
	"strconv"
)

// AccountService — методы работы с аккаунтом.
type AccountService struct{ baseService }

// Get возвращает реквизиты текущего аккаунта.
//
// Право ключа: public (есть у любого действующего ключа аккаунта).
//
// GET v1/account/{accountID}
func (s *AccountService) Get(ctx context.Context) (*Account, error) {
	// Ответ всегда приходит в обёртке {"account": {...}} (V1GetAccountByIdOut).
	var envelope struct {
		Account *Account `json:"account"`
	}
	if _, err := s.tr.do(ctx, "GET", s.accountPath(""), nil, &envelope); err != nil {
		return nil, err
	}
	if envelope.Account == nil {
		return nil, errAccountMissing
	}
	return envelope.Account, nil
}

// errAccountMissing — ответ GET v1/account/{accountID} не содержит поле account.
var errAccountMissing = errors.New("avito: ответ не содержит поле account")

// GetEntityTree возвращает дерево кампаний, групп и креативов аккаунта: у
// каждой сущности — ID и название.
//
// Без campaignIDs — дерево всех кампаний аккаунта. С campaignIDs — только
// перечисленные кампании (параметр campaignIDs повторяется для каждого ID).
// Пустой список равен вызову без ID. ID не проверяются: дубли, 0, чужие и
// несуществующие ID API молча пропускает. Число ID API не ограничивает, но
// длинный адрес запроса отклоняется (ошибка 414 примерно от 5000 ID):
// передавайте до ~1000 ID за вызов, для всего аккаунта — вызов без ID.
//
// Право ключа: public (есть у любого действующего ключа аккаунта). Стоимость —
// 1 API-балл.
//
// GET v1/account/{accountID}/entity-tree
func (s *AccountService) GetEntityTree(ctx context.Context, campaignIDs ...int64) (*EntityTree, error) {
	var query url.Values
	if len(campaignIDs) > 0 {
		query = url.Values{}
		for _, id := range campaignIDs {
			query.Add("campaignIDs", strconv.FormatInt(id, 10))
		}
	}
	var tree EntityTree
	if _, err := s.tr.doQuery(ctx, "GET", s.accountPath("entity-tree"), query, nil, &tree); err != nil {
		return nil, err
	}
	tree.normalize()
	return &tree, nil
}

// GetBalance возвращает баланс текущего аккаунта. Balance и BonusBalance —
// целые рубли без копеек; точные суммы — в BalanceKopeks и BonusBalanceKopeks.
//
// Право ключа: billing.read.
//
// GET v1/account/{accountID}/balance
func (s *AccountService) GetBalance(ctx context.Context) (*Balance, error) {
	var b Balance
	if _, err := s.tr.do(ctx, "GET", s.accountPath("balance"), nil, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

// SandboxAccountInput — параметры создания тестового аккаунта.
//
// Обязательные поля (swagger V1CreateAccountIn): INN, ShortName, LongName,
// OGRN, LegalAddress, LegalType (LegalTypeUL или LegalTypeIP) и Contact
// (name, phone). ActualAddress и KPP необязательны: без ActualAddress
// используется LegalAddress.
type SandboxAccountInput struct {
	INN           string         `json:"inn"`
	ShortName     string         `json:"shortName"`
	LongName      string         `json:"longName"`
	OGRN          string         `json:"ogrn"`
	LegalAddress  string         `json:"legalAddress"`
	ActualAddress string         `json:"actualAddress,omitempty"`
	Contact       map[string]any `json:"contact"`
	KPP           string         `json:"kpp,omitempty"`
	LegalType     string         `json:"legalType"`
}

// CreateSandboxAccount создаёт тестовый аккаунт (только в песочнице).
//
// Ответ 207 тоже считается успехом: аккаунт создан, но часть подготовки в
// песочнице не выполнена. Описание того, что не выполнено, — в
// CreatedAccount.Warnings (пустой список — аккаунт подготовлен полностью).
//
// Тестовые кампании, группы и креативы создаются асинхронно, после подготовки
// договора оферты: успешный ответ не гарантирует, что они уже есть, — они
// могут появиться позже или не создаться при ошибке.
//
// Права ключа не проверяются (нужен только OAuth-токен).
//
// POST v1/account/{accountID}
func (s *AccountService) CreateSandboxAccount(ctx context.Context, in SandboxAccountInput) (*CreatedAccount, error) {
	if len(in.Contact) == 0 {
		return nil, validationErrorf("для создания аккаунта необходимо передать contact")
	}
	if in.LegalType == "" {
		return nil, validationErrorf("для создания аккаунта необходимо передать legalType (%s или %s)", LegalTypeUL, LegalTypeIP)
	}
	var out CreatedAccount
	if _, err := s.tr.do(ctx, "POST", s.accountPath(""), in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
