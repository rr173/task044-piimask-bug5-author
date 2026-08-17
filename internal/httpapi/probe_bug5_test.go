package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProbeValidRedactJSONIsAccepted(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/redact", bytes.NewBufferString(`{"text":"phone 13812345678"}`))
	rec := httptest.NewRecorder()
	New().Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
