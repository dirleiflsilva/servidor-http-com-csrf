package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/dirleiflsilva/servidor-http-com-csrf/internal/config"
	"github.com/dirleiflsilva/servidor-http-com-csrf/internal/middleware"
	"github.com/dirleiflsilva/servidor-http-com-csrf/internal/model"
	"github.com/dirleiflsilva/servidor-http-com-csrf/internal/repository"
	"github.com/dirleiflsilva/servidor-http-com-csrf/internal/service"
)

type Server struct {
	service *service.AccountService
	csrf    *middleware.CSRFMiddleware
}

func NewServer(cfg config.Config, service *service.AccountService) http.Handler {
	server := &Server{
		service: service,
		csrf:    middleware.NewCSRFMiddleware(cfg.CSRFSecret),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", server.handleHealth)
	mux.HandleFunc("GET /csrf-token", server.handleCSRFToken)
	mux.Handle("POST /conta", server.csrf.Protect(http.HandlerFunc(server.handleCreateAccount)))
	mux.HandleFunc("GET /conta/{id}/saldo", server.handleGetBalance)
	mux.Handle("POST /conta/{id}/deposito", server.csrf.Protect(http.HandlerFunc(server.handleDeposit)))
	mux.Handle("POST /conta/{id}/saque", server.csrf.Protect(http.HandlerFunc(server.handleWithdraw)))
	mux.Handle("POST /conta/transferencia", server.csrf.Protect(http.HandlerFunc(server.handleTransfer)))
	mux.Handle("DELETE /conta/{id}", server.csrf.Protect(http.HandlerFunc(server.handleCloseAccount)))

	return withJSONContentType(mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleCSRFToken(w http.ResponseWriter, _ *http.Request) {
	token, err := s.csrf.IssueToken(w)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"csrf_token": token})
}

func (s *Server) handleCreateAccount(w http.ResponseWriter, r *http.Request) {
	var input model.CreateAccountInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	account, err := s.service.CreateAccount(r.Context(), input)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, account)
}

func (s *Server) handleGetBalance(w http.ResponseWriter, r *http.Request) {
	accountID, accountType, err := parseAccountRoute(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	balance, err := s.service.GetBalance(r.Context(), accountType, accountID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":    accountID,
		"tipo":  accountType,
		"saldo": balance,
	})
}

func (s *Server) handleDeposit(w http.ResponseWriter, r *http.Request) {
	s.handleAmountOperation(w, r, s.service.Deposit, "deposito realizado")
}

func (s *Server) handleWithdraw(w http.ResponseWriter, r *http.Request) {
	s.handleAmountOperation(w, r, s.service.Withdraw, "saque realizado")
}

func (s *Server) handleTransfer(w http.ResponseWriter, r *http.Request) {
	var input model.TransferInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := s.service.Transfer(r.Context(), input); err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"mensagem": "transferencia realizada"})
}

func (s *Server) handleCloseAccount(w http.ResponseWriter, r *http.Request) {
	accountID, accountType, err := parseAccountRoute(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := s.service.CloseAccount(r.Context(), accountType, accountID); err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"mensagem": "conta encerrada"})
}

func (s *Server) handleAmountOperation(
	w http.ResponseWriter,
	r *http.Request,
	operation func(ctx context.Context, input model.AmountInput) (float64, error),
	message string,
) {
	accountID, accountType, err := parseAccountRoute(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var payload struct {
		Amount float64 `json:"valor"`
	}
	if err := decodeJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	newBalance, err := operation(r.Context(), model.AmountInput{
		AccountID: accountID,
		Type:      accountType,
		Amount:    payload.Amount,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"mensagem": message,
		"saldo":    newBalance,
	})
}

func parseAccountRoute(r *http.Request) (int64, model.AccountType, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, "", errors.New("id invalido")
	}

	accountType, err := model.ParseAccountType(r.URL.Query().Get("tipo"))
	if err != nil {
		return 0, "", errors.New("informe tipo=fisica ou tipo=juridica")
	}

	return id, accountType, nil
}

func decodeJSON(r *http.Request, target any) error {
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		return err
	}

	return nil
}

func writeDomainError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest

	switch {
	case errors.Is(err, repository.ErrNotFound):
		status = http.StatusNotFound
	case strings.Contains(err.Error(), "saldo insuficiente"):
		status = http.StatusUnprocessableEntity
	}

	writeError(w, status, err)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"erro": err.Error()})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func withJSONContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}
