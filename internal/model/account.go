package model

import "errors"

type AccountType string

const (
	AccountTypePessoaFisica   AccountType = "fisica"
	AccountTypePessoaJuridica AccountType = "juridica"
)

var ErrInvalidAccountType = errors.New("tipo de conta invalido")

func ParseAccountType(value string) (AccountType, error) {
	switch AccountType(value) {
	case AccountTypePessoaFisica, AccountTypePessoaJuridica:
		return AccountType(value), nil
	default:
		return "", ErrInvalidAccountType
	}
}

type Account struct {
	ID       int64       `json:"id"`
	Type     AccountType `json:"tipo"`
	Name     string      `json:"nome"`
	Category string      `json:"categoria"`
	Email    string      `json:"email"`
	Phone    string      `json:"celular"`
	Age      int         `json:"idade"`
	Balance  float64     `json:"saldo"`
	Income   *float64    `json:"renda_mensal,omitempty"`
	Revenue  *float64    `json:"faturamento,omitempty"`
}

type CreateAccountInput struct {
	Type     AccountType `json:"tipo"`
	Name     string      `json:"nome"`
	Category string      `json:"categoria"`
	Email    string      `json:"email"`
	Phone    string      `json:"celular"`
	Age      int         `json:"idade"`
	Balance  float64     `json:"saldo"`
	Income   *float64    `json:"renda_mensal,omitempty"`
	Revenue  *float64    `json:"faturamento,omitempty"`
}

type AmountInput struct {
	AccountID int64
	Type      AccountType
	Amount    float64 `json:"valor"`
}

type TransferInput struct {
	FromID   int64       `json:"conta_origem_id"`
	FromType AccountType `json:"conta_origem_tipo"`
	ToID     int64       `json:"conta_destino_id"`
	ToType   AccountType `json:"conta_destino_tipo"`
	Amount   float64     `json:"valor"`
}
