package middleware

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
)

const (
	csrfCookieName = "csrf_token"
	csrfHeaderName = "X-CSRF-Token"
)

type CSRFMiddleware struct {
	secret []byte
}

func NewCSRFMiddleware(secret string) *CSRFMiddleware {
	return &CSRFMiddleware{secret: []byte(secret)}
}

func (m *CSRFMiddleware) Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			if err := m.validateRequest(r); err != nil {
				http.Error(w, err.Error(), http.StatusForbidden)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

func (m *CSRFMiddleware) IssueToken(w http.ResponseWriter) (string, error) {
	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}

	token := base64.RawURLEncoding.EncodeToString(nonce)
	signed := token + "." + m.sign(token)

	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookieName,
		Value:    signed,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   false,
	})

	return token, nil
}

func (m *CSRFMiddleware) validateRequest(r *http.Request) error {
	headerToken := strings.TrimSpace(r.Header.Get(csrfHeaderName))
	if headerToken == "" {
		return errors.New("token csrf ausente")
	}

	cookie, err := r.Cookie(csrfCookieName)
	if err != nil {
		return errors.New("cookie csrf ausente")
	}

	token, signature, ok := strings.Cut(cookie.Value, ".")
	if !ok || token == "" || signature == "" {
		return errors.New("cookie csrf invalido")
	}

	if !hmac.Equal([]byte(signature), []byte(m.sign(token))) {
		return errors.New("assinatura csrf invalida")
	}

	if !hmac.Equal([]byte(headerToken), []byte(token)) {
		return errors.New("token csrf invalido")
	}

	return nil
}

func (m *CSRFMiddleware) sign(token string) string {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(token))
	return hex.EncodeToString(mac.Sum(nil))
}
