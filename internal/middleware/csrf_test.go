package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProtectAcceptsValidToken(t *testing.T) {
	mw := NewCSRFMiddleware("secret")
	rec := httptest.NewRecorder()

	token, err := mw.IssueToken(rec)
	if err != nil {
		t.Fatalf("issuing token: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/conta", nil)
	req.Header.Set(csrfHeaderName, token)
	req.AddCookie(rec.Result().Cookies()[0])

	nextCalled := false
	mw.Protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(httptest.NewRecorder(), req)

	if !nextCalled {
		t.Fatal("expected next handler to be called")
	}
}

func TestIssueTokenReturnsJSONCompatibleValue(t *testing.T) {
	mw := NewCSRFMiddleware("secret")
	rec := httptest.NewRecorder()

	token, err := mw.IssueToken(rec)
	if err != nil {
		t.Fatalf("issuing token: %v", err)
	}

	payload := map[string]string{"csrf_token": token}
	if err := json.NewEncoder(httptest.NewRecorder()).Encode(payload); err != nil {
		t.Fatalf("encoding token: %v", err)
	}
}
