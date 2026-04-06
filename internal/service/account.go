package service

import (
	"context"
	"errors"
	"strings"

	"github.com/dirleiflsilva/servidor-http-com-csrf/internal/model"
	"github.com/dirleiflsilva/servidor-http-com-csrf/internal/repository"
)

type AccountService struct {
	repo repository.Repository
}

func NewAccountService(repo repository.Repository) *AccountService {
	return &AccountService{repo: repo}
}

func (s *AccountService) CreateAccount(ctx context.Context, input model.CreateAccountInput) (model.Account, error) {
	if err := validateCreateAccount(input); err != nil {
		return model.Account{}, err
	}

	return s.repo.CreateAccount(ctx, normalizeCreateAccount(input))
}

func (s *AccountService) GetBalance(ctx context.Context, accountType model.AccountType, id int64) (float64, error) {
	if id <= 0 {
		return 0, errors.New("id da conta deve ser maior que zero")
	}

	return s.repo.GetBalance(ctx, accountType, id)
}

func (s *AccountService) Deposit(ctx context.Context, input model.AmountInput) (float64, error) {
	if err := validateAmount(input); err != nil {
		return 0, err
	}

	return s.repo.Deposit(ctx, input)
}

func (s *AccountService) Withdraw(ctx context.Context, input model.AmountInput) (float64, error) {
	if err := validateAmount(input); err != nil {
		return 0, err
	}

	return s.repo.Withdraw(ctx, input)
}

func (s *AccountService) Transfer(ctx context.Context, input model.TransferInput) error {
	if input.FromID <= 0 || input.ToID <= 0 {
		return errors.New("ids das contas devem ser maiores que zero")
	}

	if input.Amount <= 0 {
		return errors.New("valor deve ser maior que zero")
	}

	if input.FromID == input.ToID && input.FromType == input.ToType {
		return errors.New("a transferencia exige contas diferentes")
	}

	if _, err := model.ParseAccountType(string(input.FromType)); err != nil {
		return err
	}

	if _, err := model.ParseAccountType(string(input.ToType)); err != nil {
		return err
	}

	return s.repo.Transfer(ctx, input)
}

func (s *AccountService) CloseAccount(ctx context.Context, accountType model.AccountType, id int64) error {
	if id <= 0 {
		return errors.New("id da conta deve ser maior que zero")
	}

	return s.repo.CloseAccount(ctx, accountType, id)
}

func validateCreateAccount(input model.CreateAccountInput) error {
	if _, err := model.ParseAccountType(string(input.Type)); err != nil {
		return err
	}

	if strings.TrimSpace(input.Name) == "" {
		return errors.New("nome e obrigatorio")
	}

	if strings.TrimSpace(input.Email) == "" {
		return errors.New("email e obrigatorio")
	}

	if strings.TrimSpace(input.Phone) == "" {
		return errors.New("celular e obrigatorio")
	}

	if input.Age < 0 {
		return errors.New("idade nao pode ser negativa")
	}

	if input.Balance < 0 {
		return errors.New("saldo inicial nao pode ser negativo")
	}

	switch input.Type {
	case model.AccountTypePessoaFisica:
		if input.Income == nil || *input.Income < 0 {
			return errors.New("renda_mensal deve ser informada e nao pode ser negativa")
		}
	case model.AccountTypePessoaJuridica:
		if input.Revenue == nil || *input.Revenue < 0 {
			return errors.New("faturamento deve ser informado e nao pode ser negativo")
		}
	}

	return nil
}

func validateAmount(input model.AmountInput) error {
	if input.AccountID <= 0 {
		return errors.New("id da conta deve ser maior que zero")
	}

	if _, err := model.ParseAccountType(string(input.Type)); err != nil {
		return err
	}

	if input.Amount <= 0 {
		return errors.New("valor deve ser maior que zero")
	}

	return nil
}

func normalizeCreateAccount(input model.CreateAccountInput) model.CreateAccountInput {
	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.TrimSpace(input.Email)
	input.Phone = strings.TrimSpace(input.Phone)
	input.Category = strings.TrimSpace(input.Category)
	return input
}
