package middleware

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestErrorHandler(t *testing.T) {
	requestErr := errors.New("private request detail")
	tests := []struct {
		name       string
		report     bool
		write      bool
		wantMapped bool
		wantStatus int
		wantBody   string
	}{
		// REVIEW: Именованные поля покажут смысл каждого bool прямо в сценарии.
		{"success", false, true, false, http.StatusCreated, "original"},
		{"mapped error", true, false, true, http.StatusBadRequest, `{"message":"bad request"}`},
		{"already written", true, true, false, http.StatusCreated, "original"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewTextHandler(&logs, nil))
			mapped := false
			router := gin.New()
			router.Use(ErrorHandler(logger, func(err error) (int, any) {
				mapped = true
				if !errors.Is(err, requestErr) {
					t.Fatalf("mapper received %v, want %v", err, requestErr)
				}
				return http.StatusBadRequest, gin.H{"message": "bad request"}
			}))
			router.GET("/test", func(ctx *gin.Context) {
				if tt.write {
					ctx.String(http.StatusCreated, "original")
				}
				if tt.report {
					ctx.Error(requestErr)
				}
			})

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/test", nil))

			if mapped != tt.wantMapped {
				t.Errorf("mapper called = %t, want %t", mapped, tt.wantMapped)
			}
			if recorder.Code != tt.wantStatus || recorder.Body.String() != tt.wantBody {
				t.Errorf("response = %d %q, want %d %q", recorder.Code, recorder.Body.String(), tt.wantStatus, tt.wantBody)
			}
			if !tt.report {
				if logs.Len() != 0 {
					t.Errorf("unexpected error log: %s", &logs)
				}
				return
			}
			if strings.Contains(logs.String(), requestErr.Error()) {
				t.Error("log contains private error details")
			}
			for _, field := range []string{"method=GET", "path=/test", "status=" + strconv.Itoa(tt.wantStatus)} {
				if !strings.Contains(logs.String(), field) {
					t.Errorf("log missing %q: %s", field, &logs)
				}
			}
		})
	}
}
