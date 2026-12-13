package api

import (
	"net/http/httptest"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGRPCErrorMapping(t *testing.T) {
	for _, tc := range []struct {
		code codes.Code
		http int
	}{{codes.InvalidArgument, 400}, {codes.FailedPrecondition, 409}, {codes.Aborted, 409}, {codes.DeadlineExceeded, 504}, {codes.Canceled, 504}, {codes.Internal, 500}, {codes.Unavailable, 500}} {
		t.Run(tc.code.String(), func(t *testing.T) {
			w := httptest.NewRecorder()
			internalError(w, status.Error(tc.code, "failure"))
			if w.Code != tc.http {
				t.Fatalf("got %d want %d", w.Code, tc.http)
			}
		})
	}
}
