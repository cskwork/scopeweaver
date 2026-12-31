package report

import (
	"encoding/csv"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/cskwork/scopeweaver/db"
	"github.com/cskwork/scopeweaver/locale"
)

// interceptCSVColumns are locale keys, in column order.
var interceptCSVColumns = []string{
	"audit.requested_at", "audit.decided_at", "audit.status", "audit.source", "audit.tool", "audit.parameters",
	"audit.rule", "audit.reason", "audit.task", "audit.conversation", "audit.agent", "audit.execution",
	"audit.decided_by", // appended last so existing column positions keep working
}

// InterceptCSV writes approval records as CSV rows with a UTF-8 BOM for Excel.
// Headers follow the requested language; status values stay machine-readable.
type InterceptCSV struct {
	w       io.Writer
	csv     *csv.Writer
	lang    locale.Lang
	started bool
}

func NewInterceptCSV(w io.Writer, lang locale.Lang) *InterceptCSV {
	return &InterceptCSV{w: w, csv: csv.NewWriter(w), lang: lang}
}

func (c *InterceptCSV) start() error {
	if c.started {
		return nil
	}
	c.started = true
	if _, err := io.WriteString(c.w, "\xEF\xBB\xBF"); err != nil {
		return err
	}
	header := []string{"ID"}
	for _, key := range interceptCSVColumns {
		header = append(header, locale.Text(c.lang, key))
	}
	return c.csv.Write(header)
}

func (c *InterceptCSV) Write(r *db.InterceptDetail) error {
	if err := c.start(); err != nil {
		return err
	}
	rule, execution := r.RuleName, ""
	if r.Audit != nil {
		execution = r.Audit.ExecutionStatus
		if rule == "" { // The rule may have been deleted since the decision.
			rule = r.Audit.RuleName
		}
	}
	task, conversation := "", ""
	if r.TaskID != nil {
		task = *r.TaskID
	}
	if r.ConversationID != nil {
		conversation = strconv.FormatInt(*r.ConversationID, 10)
	}
	row := []string{
		strconv.FormatInt(r.ID, 10), csvTime(&r.CreatedAt), csvTime(r.DecidedAt), r.Status, r.DecisionSource,
		r.ToolName, string(r.ToolInput), rule, r.Reason, task, conversation, r.AgentName, execution, r.DecidedBy,
	}
	for i := range row {
		row[i] = plainCell(row[i])
	}
	return c.csv.Write(row)
}

// Close flushes buffered rows. An export without matches still has its header.
func (c *InterceptCSV) Close() error {
	if err := c.start(); err != nil {
		return err
	}
	c.csv.Flush()
	return c.csv.Error()
}

func csvTime(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// plainCell stops a spreadsheet from running recorded text as a formula. Agent and
// target output is untrusted, and an auditor opens this file in Excel.
func plainCell(value string) string {
	if value != "" && strings.ContainsRune("=+-@\t\r\n", rune(value[0])) {
		return "'" + value
	}
	return value
}
