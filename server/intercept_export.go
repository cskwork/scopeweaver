package server

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/cskwork/scopeweaver/db"
	"github.com/cskwork/scopeweaver/locale"
	"github.com/cskwork/scopeweaver/report"
)

// interceptRecordWriter receives audit records one at a time so that an export of
// any length is complete and never held in memory.
type interceptRecordWriter interface {
	Write(*db.InterceptDetail) error
	Close() error
}

// interceptExport streams every approval record matching the list filters.
//
//	GET /api/intercept/export?format=csv|json&view=full|summary&task_id=&status=&decision_source=&q=&from=&to=
func (s *Server) interceptExport(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	// Unspecified view retains the original full export contract. A malformed
	// explicit view must never fall back to a more detailed download.
	q, err := url.ParseQuery(r.URL.RawQuery)
	view := q.Get("view")
	if err != nil || (q.Has("view") && (len(q["view"]) != 1 || (view != "full" && view != "summary"))) {
		writeErr(w, http.StatusBadRequest, locale.Text(responseLanguage(w), "view must be summary or full"))
		return
	}
	summary := view == "summary"
	filter, err := interceptFilterParams(q)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var out interceptRecordWriter
	format, contentType := q.Get("format"), "text/csv; charset=utf-8"
	switch format {
	case "", "csv":
		format = "csv"
		if summary {
			out = report.NewApprovalSummaryCSV(w, locale.FromRequest(r))
		} else {
			out = report.NewInterceptCSV(w, locale.FromRequest(r))
		}
	case "json":
		contentType = "application/json; charset=utf-8"
		out = &interceptJSON{w: w, summary: summary}
	default:
		writeErr(w, http.StatusBadRequest, locale.Text(responseLanguage(w), "format must be csv or json"))
		return
	}
	w.Header().Set("Content-Type", contentType)
	prefix := "approvals"
	if summary {
		prefix = "approvals-summary"
		w.Header().Set("X-ScopeWeaver-Export", "summary")
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-%s.%s"`, prefix, time.Now().Format("20060102-150405"), format))

	started := false
	err = pg.EachInterceptExport(r.Context(), q.Get("task_id"), filter, summary, func(record *db.InterceptDetail) error {
		started = true
		return out.Write(record)
	})
	if err != nil && !started {
		w.Header().Del("Content-Disposition")
		w.Header().Del("X-ScopeWeaver-Export")
		if summary {
			writeErr(w, http.StatusInternalServerError, locale.Text(responseLanguage(w), "Could not export the approval summary."))
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if err == nil {
		err = out.Close()
	}
	if err != nil {
		// The status line is already on the wire. Dropping the connection makes the
		// client report a failed download instead of saving a truncated audit file.
		if !summary && r.Context().Err() == nil {
			log.Printf("[intercept] export: %v", err)
		}
		panic(http.ErrAbortHandler)
	}
}

// interceptJSON writes records as one JSON array, including the audit detail that
// does not fit a flat CSV row.
type interceptJSON struct {
	w       io.Writer
	count   int
	summary bool
}

func (j *interceptJSON) Write(record *db.InterceptDetail) error {
	var value any = record
	if j.summary {
		value = report.SummarizeApproval(record)
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	separator := ",\n"
	if j.count == 0 {
		separator = "[\n"
	}
	j.count++
	_, err = j.w.Write(append([]byte(separator), raw...))
	return err
}

func (j *interceptJSON) Close() error {
	end := "\n]\n"
	if j.count == 0 {
		end = "[]\n"
	}
	_, err := io.WriteString(j.w, end)
	return err
}
