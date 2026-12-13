package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"gateway/internal/auth"
)

func TestAuthorization(t *testing.T) {
	key := auth.Key("test-key")
	token, err := key.Issue("user")
	if err != nil {
		t.Fatal(err)
	}
	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: "user", ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour))}).SignedString([]byte(key))
	if err != nil {
		t.Fatal(err)
	}
	handler := Authorized(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }), nil, key, time.Second)
	for _, tc := range []struct {
		path, header string
		want         int
	}{
		{"/ping", "", 204}, {"/ready", "", 204}, {"/api/transactions", "", 401},
		{"/api/transactions/export.csv", "Bearer " + expired, 401},
		{"/api/budgets", "Bearer " + token + "x", 401},
		{"/api/reports/summary", "Bearer " + token, 204},
	} {
		req := httptest.NewRequest("GET", tc.path, nil)
		req.Header.Set("Authorization", tc.header)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s: got %d, want %d", tc.path, w.Code, tc.want)
		}
	}
}
