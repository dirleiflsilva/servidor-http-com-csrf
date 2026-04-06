package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/dirleiflsilva/servidor-http-com-csrf/internal/model"
)

var ErrNotFound = errors.New("conta nao encontrada")

type Repository interface {
	CreateAccount(ctx context.Context, input model.CreateAccountInput) (model.Account, error)
	GetBalance(ctx context.Context, accountType model.AccountType, id int64) (float64, error)
	Deposit(ctx context.Context, input model.AmountInput) (float64, error)
	Withdraw(ctx context.Context, input model.AmountInput) (float64, error)
	Transfer(ctx context.Context, input model.TransferInput) error
	CloseAccount(ctx context.Context, accountType model.AccountType, id int64) error
}

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) CreateAccount(ctx context.Context, input model.CreateAccountInput) (model.Account, error) {
	query := ""
	args := []any{}

	switch input.Type {
	case model.AccountTypePessoaFisica:
		query = `
			INSERT INTO pessoa_fisica (renda_mensal, idade, nome_completo, celular, email, categoria, saldo)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, renda_mensal, idade, nome_completo, celular, email, categoria, saldo
		`
		args = []any{valueOrZero(input.Income), input.Age, input.Name, input.Phone, input.Email, input.Category, input.Balance}
	case model.AccountTypePessoaJuridica:
		query = `
			INSERT INTO pessoa_juridica (faturamento, idade, nome_fantasia, celular, email_corporativo, categoria, saldo)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, faturamento, idade, nome_fantasia, celular, email_corporativo, categoria, saldo
		`
		args = []any{valueOrZero(input.Revenue), input.Age, input.Name, input.Phone, input.Email, input.Category, input.Balance}
	default:
		return model.Account{}, model.ErrInvalidAccountType
	}

	var account model.Account
	account.Type = input.Type

	switch input.Type {
	case model.AccountTypePessoaFisica:
		var income float64
		if err := r.db.QueryRowContext(ctx, query, args...).Scan(
			&account.ID,
			&income,
			&account.Age,
			&account.Name,
			&account.Phone,
			&account.Email,
			&account.Category,
			&account.Balance,
		); err != nil {
			return model.Account{}, err
		}
		account.Income = &income
	case model.AccountTypePessoaJuridica:
		var revenue float64
		if err := r.db.QueryRowContext(ctx, query, args...).Scan(
			&account.ID,
			&revenue,
			&account.Age,
			&account.Name,
			&account.Phone,
			&account.Email,
			&account.Category,
			&account.Balance,
		); err != nil {
			return model.Account{}, err
		}
		account.Revenue = &revenue
	}

	return account, nil
}

func (r *PostgresRepository) GetBalance(ctx context.Context, accountType model.AccountType, id int64) (float64, error) {
	query, err := balanceQuery(accountType)
	if err != nil {
		return 0, err
	}

	var balance float64
	if err := r.db.QueryRowContext(ctx, query, id).Scan(&balance); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, err
	}

	return balance, nil
}

func (r *PostgresRepository) Deposit(ctx context.Context, input model.AmountInput) (float64, error) {
	return r.updateBalance(ctx, input, "saldo + $1")
}

func (r *PostgresRepository) Withdraw(ctx context.Context, input model.AmountInput) (float64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	balance, err := r.lockedBalance(ctx, tx, input.Type, input.AccountID)
	if err != nil {
		return 0, err
	}

	if balance < input.Amount {
		return 0, errors.New("saldo insuficiente")
	}

	newBalance, err := updateBalanceTx(ctx, tx, input, "saldo - $1")
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return newBalance, nil
}

func (r *PostgresRepository) Transfer(ctx context.Context, input model.TransferInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	sourceBalance, err := r.lockedBalance(ctx, tx, input.FromType, input.FromID)
	if err != nil {
		return err
	}

	if sourceBalance < input.Amount {
		return errors.New("saldo insuficiente para transferencia")
	}

	if _, err := updateBalanceTx(ctx, tx, model.AmountInput{
		AccountID: input.FromID,
		Type:      input.FromType,
		Amount:    input.Amount,
	}, "saldo - $1"); err != nil {
		return err
	}

	if _, err := updateBalanceTx(ctx, tx, model.AmountInput{
		AccountID: input.ToID,
		Type:      input.ToType,
		Amount:    input.Amount,
	}, "saldo + $1"); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PostgresRepository) CloseAccount(ctx context.Context, accountType model.AccountType, id int64) error {
	table, err := tableForType(accountType)
	if err != nil {
		return err
	}

	query := fmt.Sprintf("DELETE FROM %s WHERE id = $1", table)
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *PostgresRepository) updateBalance(ctx context.Context, input model.AmountInput, expression string) (float64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	if _, err := r.lockedBalance(ctx, tx, input.Type, input.AccountID); err != nil {
		return 0, err
	}

	newBalance, err := updateBalanceTx(ctx, tx, input, expression)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return newBalance, nil
}

func (r *PostgresRepository) lockedBalance(ctx context.Context, tx *sql.Tx, accountType model.AccountType, id int64) (float64, error) {
	table, err := tableForType(accountType)
	if err != nil {
		return 0, err
	}

	query := fmt.Sprintf("SELECT saldo FROM %s WHERE id = $1 FOR UPDATE", table)
	var balance float64
	if err := tx.QueryRowContext(ctx, query, id).Scan(&balance); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, err
	}

	return balance, nil
}

func updateBalanceTx(ctx context.Context, tx *sql.Tx, input model.AmountInput, expression string) (float64, error) {
	table, err := tableForType(input.Type)
	if err != nil {
		return 0, err
	}

	query := fmt.Sprintf("UPDATE %s SET saldo = %s WHERE id = $2 RETURNING saldo", table, expression)
	var balance float64
	if err := tx.QueryRowContext(ctx, query, input.Amount, input.AccountID).Scan(&balance); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, err
	}

	return balance, nil
}

func balanceQuery(accountType model.AccountType) (string, error) {
	table, err := tableForType(accountType)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("SELECT saldo FROM %s WHERE id = $1", table), nil
}

func tableForType(accountType model.AccountType) (string, error) {
	switch accountType {
	case model.AccountTypePessoaFisica:
		return "pessoa_fisica", nil
	case model.AccountTypePessoaJuridica:
		return "pessoa_juridica", nil
	default:
		return "", model.ErrInvalidAccountType
	}
}

func valueOrZero(value *float64) float64 {
	if value == nil {
		return 0
	}
	return *value
}
