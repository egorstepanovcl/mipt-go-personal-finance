package api

import (
	"net/http"
	"strings"
	"time"

	"gateway/internal/auth"
	pb "gateway/ledger/v1"
)

func Authorized(next http.Handler, client pb.AuthServiceClient, key auth.Key, timeout time.Duration) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/ping", next)
	mux.Handle("/ready", next)
	mux.Handle("/auth/register", Timeout(timeout, credentials(client, true)))
	mux.Handle("/auth/login", Timeout(timeout, credentials(client, false)))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") || !key.Valid(token) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, 401, "valid bearer token required")
			return
		}
		next.ServeHTTP(w, r)
	})
	return mux
}

func credentials(client pb.AuthServiceClient, register bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeError(w, 405, methodNotAllowedMessage)
			return
		}
		var c pb.Credentials
		if err := readJSON(w, r, &c); err != nil {
			writeError(w, 400, "invalid credentials format")
			return
		}
		if register {
			if _, err := client.Register(r.Context(), &c); err != nil {
				internalError(w, err)
				return
			}
			writeJSON(w, 201, map[string]string{"login": c.Login})
			return
		}
		token, err := client.Login(r.Context(), &c)
		if err != nil {
			internalError(w, err)
			return
		}
		writeJSON(w, 200, token)
	}
}
