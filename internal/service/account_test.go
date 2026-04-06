package service

import (
	"context"
	"testing"

	"github.com/dirleiflsilva/servidor-http-com-csrf/internal/model"
)

type stubRepository struct{}

func (stubRepository) CreateAccount(context.Context, model.CreateAccountInput) (model.Account, error) {
	return model.Account{}, nil
}

func (stubRepository) GetBalance(context.Context, model.AccountType, int64) (float64, error) {
	return 0, nil
}

func (stubRepository) Deposit(context.Context, model.AmountInput) (float64, error) {
	return 0, nil
}

func (stubRepository) Withdraw(context.Context, model.AmountInput) (float64, error) {
	return 0, nil
}

func (stubRepository) Transfer(context.Context, model.TransferInput) error {
	return nil
}

func (stubRepository) CloseAccount(context.Context, model.AccountType, int64) error {
	return nil
}

func TestCreateAccountRequiresIncomeForPessoaFisica(t *testing.T) {
	service := NewAccountService(stubRepository{})

	_, err := service.CreateAccount(context.Background(), model.CreateAccountInput{
		Type:  model.AccountTypePessoaFisica,
		Name:  "Ana",
		Email: "ana@example.com",
		Phone: "11999999999",
	})

	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestTransferRejectsSameAccount(t *testing.T) {
	service := NewAccountService(stubRepository{})

	err := service.Transfer(context.Background(), model.TransferInput{
		FromID:   1,
		FromType: model.AccountTypePessoaFisica,
		ToID:     1,
		ToType:   model.AccountTypePessoaFisica,
		Amount:   10,
	})

	if err == nil {
		t.Fatal("expected validation error")
	}
}
