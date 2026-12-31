package db

import (
	"fmt"
	"strings"
	"time"
)

// InterceptApprovalFilter narrows approval history. Every field is optional and
// they combine with AND; the zero value matches all records.
type InterceptApprovalFilter struct {
	Status         string
	DecisionSource string
	Query          string    // Case-insensitive substring, or an exact record number such as "#93".
	From           time.Time // Requested at or after.
	To             time.Time // Requested before.
}

// approvalSearchColumns are the values an operator can see in the record list.
var approvalSearchColumns = []string{
	"ip.tool_name", "ip.agent_name", "ip.task_id", "ip.reason", "ir.name", "c.title",
}

// where builds the parameterised condition shared by the list, its total and the
// export, so an exported file always holds exactly the records on screen.
func (f InterceptApprovalFilter) where(taskID string) (string, []any) {
	conditions := []string{}
	args := []any{}
	bind := func(value any) string {
		args = append(args, value)
		return "$" + fmt.Sprint(len(args))
	}
	if taskID != "" {
		conditions = append(conditions, "ip.task_id="+bind(taskID))
	}
	if f.Status != "" {
		conditions = append(conditions, "ip.status="+bind(f.Status))
	}
	if f.DecisionSource != "" {
		conditions = append(conditions, approvalDecisionSource+"="+bind(f.DecisionSource))
	}
	if !f.From.IsZero() {
		conditions = append(conditions, "ip.created_at>="+bind(f.From))
	}
	if !f.To.IsZero() {
		conditions = append(conditions, "ip.created_at<"+bind(f.To))
	}
	if query := strings.TrimSpace(f.Query); query != "" {
		pattern := bind(likePattern(query))
		matches := make([]string, 0, len(approvalSearchColumns)+2)
		for _, column := range approvalSearchColumns {
			matches = append(matches, column+" ILIKE "+pattern)
		}
		matches = append(matches,
			// Values only: a key such as "command" is in nearly every record.
			`EXISTS (SELECT 1 FROM jsonb_path_query(ip.tool_input, 'strict $.**') AS v
				WHERE jsonb_typeof(v) NOT IN ('object','array') AND v #>> '{}' ILIKE `+pattern+")",
			"ip.id::text="+bind(strings.TrimPrefix(query, "#")))
		conditions = append(conditions, "("+strings.Join(matches, " OR ")+")")
	}
	if len(conditions) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conditions, " AND "), args
}

// likePattern matches text literally: %, _ and \ are ordinary characters in commands.
func likePattern(text string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text) + "%"
}
