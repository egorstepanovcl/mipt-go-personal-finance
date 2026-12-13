package api

import (
	"bytes"
	"context"
	"net/http"
	"time"
)

const DefaultTimeout = 2 * time.Second

type responseBuffer struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func (b *responseBuffer) Header() http.Header { return b.header }
func (b *responseBuffer) WriteHeader(code int) {
	if b.status == 0 {
		b.status = code
	}
}

func (b *responseBuffer) Write(p []byte) (int, error) {
	if b.status == 0 {
		b.status = http.StatusOK
	}
	return b.body.Write(p)
}

// Ожидает кооперативной отмены сервиса и SQL, не оставляя фонового обработчика.
func Timeout(duration time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), duration)
		defer cancel()
		b := &responseBuffer{header: make(http.Header)}
		if ctx.Err() == nil {
			next.ServeHTTP(b, r.WithContext(ctx))
		}
		if ctx.Err() != nil {
			writeError(w, http.StatusGatewayTimeout, "request timed out or canceled")
			return
		}
		for key, values := range b.header {
			w.Header()[key] = values
		}
		if b.status == 0 {
			b.status = http.StatusOK
		}
		w.WriteHeader(b.status)
		w.Write(b.body.Bytes())
	})
}
