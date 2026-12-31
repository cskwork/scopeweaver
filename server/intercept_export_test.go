package server

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/cskwork/scopeweaver/db"
	"github.com/cskwork/scopeweaver/intercept"
	"github.com/cskwork/scopeweaver/internal/dbtest"
)

func TestInterceptExportHTTP(t *testing.T) {
	d, err := db.Open(dbtest.DSN(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	s := &Server{m: &Manager{pg: d, interceptor: intercept.New(d)}, jwtKey: []byte("approval-export-test-key")}
	h := s.Handler()
	token, err := signJWT(s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	const scope = "approval-http-export"
	t.Cleanup(func() { _, _ = d.Exec(`DELETE FROM intercept_pending WHERE task_id=$1`, scope) })
	// More rows than any list page: an audit export must not be capped.
	for i := range 130 {
		status := "allowed"
		if i%2 == 0 {
			status = "denied"
		}
		if _, err := d.CreateDecidedIntercept(0, 0, scope, "test", "Bash", []byte(`{"command":"id"}`), status, "fixture",
			&db.InterceptAudit{ExecutionStatus: "not_executed", InputDigest: "digest"}); err != nil {
			t.Fatal(err)
		}
	}
	do := func(query string, auth bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/api/intercept/export?task_id="+scope+query, nil)
		if auth {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if rec := do("", false); rec.Code != http.StatusUnauthorized {
		t.Fatalf("export without a session: %d", rec.Code)
	}
	for _, query := range []string{"&format=xml", "&status=nope", "&from=yesterday", "&to=2026-01-01", "&q=%00", "&q=" + strings.Repeat("a", 201)} {
		if rec := do(query, true); rec.Code != http.StatusBadRequest || rec.Header().Get("Content-Disposition") != "" {
			t.Fatalf("%s: %d %v", query, rec.Code, rec.Header())
		}
	}
	rec := do("", true)
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(rec.Body.String(), "\xEF\xBB\xBF"))).ReadAll()
	if err != nil || rec.Code != 200 || len(rows) != 131 || !strings.Contains(rec.Header().Get("Content-Disposition"), ".csv") {
		t.Fatalf("csv: code=%d rows=%d err=%v headers=%v", rec.Code, len(rows), err, rec.Header())
	}
	var details []db.InterceptDetail
	rec = do("&format=json&status=denied&q="+url.QueryEscape(`"command": "id"`), true)
	if err := json.Unmarshal(rec.Body.Bytes(), &details); err != nil || len(details) != 0 {
		t.Fatalf("JSON syntax is not searchable text: %d %v", len(details), err)
	}
	rec = do("&format=json&status=denied", true)
	if err := json.Unmarshal(rec.Body.Bytes(), &details); err != nil || len(details) != 65 || details[0].Audit == nil || details[0].Audit.InputDigest != "digest" {
		t.Fatalf("json: %d records, %v", len(details), err)
	}
}
