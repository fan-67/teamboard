package store

import (
	"fmt"
	"strconv"
	"strings"
)

// Dialect abstracts the minimal SQL syntax differences across relational databases.
type Dialect interface {
	Name() string
	// Rebind converts '?' placeholders into the driver's native placeholder syntax.
	Rebind(query string) string
	// InsertIDQuery returns (modifiedSQL, useReturning).
	InsertIDQuery(insertSQL string) (string, bool)
	// IsUniqueViolation reports whether err represents a unique constraint violation.
	IsUniqueViolation(err error) bool
}

type sqliteDialect struct{}

func (sqliteDialect) Name() string                          { return "sqlite" }
func (sqliteDialect) Rebind(q string) string                { return q }
func (sqliteDialect) InsertIDQuery(q string) (string, bool) { return q, false }
func (sqliteDialect) IsUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint") || strings.Contains(msg, "constraint_unique")
}

type postgresDialect struct{}

func (postgresDialect) Name() string { return "postgres" }

func (postgresDialect) Rebind(query string) string {
	var b strings.Builder
	b.Grow(len(query) + 16)
	idx := 1
	inSingle := false
	for i := 0; i < len(query); i++ {
		ch := query[i]
		if ch == '\'' {
			inSingle = !inSingle
			b.WriteByte(ch)
			continue
		}
		if ch == '?' && !inSingle {
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(idx))
			idx++
			continue
		}
		b.WriteByte(ch)
	}
	return b.String()
}

func (postgresDialect) InsertIDQuery(insertSQL string) (string, bool) {
	trimmed := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(insertSQL), ";"))
	if strings.Contains(strings.ToUpper(trimmed), "RETURNING ") {
		return trimmed, true
	}
	return fmt.Sprintf("%s RETURNING id", trimmed), true
}

func (postgresDialect) IsUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "23505") || strings.Contains(msg, "duplicate key")
}
