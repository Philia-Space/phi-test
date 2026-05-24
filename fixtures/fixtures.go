// Package fixtures provides test fixture loading and generation helpers.
package fixtures

import (
	"database/sql"
	"fmt"
	"reflect"
	"strings"
)

// Loader loads test fixtures into a database.
type Loader struct {
	db *sql.DB
}

// NewLoader creates a new fixture loader.
func NewLoader(db *sql.DB) *Loader {
	return &Loader{db: db}
}

// Load inserts a single record from a struct.
func (l *Loader) Load(table string, record interface{}) error {
	val := reflect.ValueOf(record)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	if val.Kind() != reflect.Struct {
		return fmt.Errorf("fixture must be a struct, got %T", record)
	}

	typ := val.Type()
	var columns []string
	var placeholders []string
	var values []interface{}

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		if field.PkgPath != "" { // skip unexported
			continue
		}
		columns = append(columns, field.Tag.Get("db"))
		placeholders = append(placeholders, fmt.Sprintf("$%d", len(values)+1))
		values = append(values, val.Field(i).Interface())
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		table,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "))

	_, err := l.db.Exec(query, values...)
	if err != nil {
		return fmt.Errorf("failed to load fixture into %s: %w", table, err)
	}
	return nil
}

// LoadMany inserts multiple records.
func (l *Loader) LoadMany(table string, records []interface{}) error {
	for i, record := range records {
		if err := l.Load(table, record); err != nil {
			return fmt.Errorf("failed to load fixture %d: %w", i, err)
		}
	}
	return nil
}

// FromMap inserts a record from a map.
func (l *Loader) FromMap(table string, data map[string]interface{}) error {
	var columns []string
	var placeholders []string
	var values []interface{}

	i := 1
	for col, val := range data {
		columns = append(columns, col)
		placeholders = append(placeholders, fmt.Sprintf("$%d", i))
		values = append(values, val)
		i++
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		table,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "))

	_, err := l.db.Exec(query, values...)
	if err != nil {
		return fmt.Errorf("failed to load fixture into %s: %w", table, err)
	}
	return nil
}

// FromSQL executes raw SQL to load fixtures.
func (l *Loader) FromSQL(sql string, args ...interface{}) error {
	_, err := l.db.Exec(sql, args...)
	if err != nil {
		return fmt.Errorf("failed to execute fixture SQL: %w", err)
	}
	return nil
}

// Generator generates test data.
type Generator struct {
	counter int
}

// NewGenerator creates a new fixture generator.
func NewGenerator() *Generator {
	return &Generator{counter: 1}
}

// Email generates a unique test email.
func (g *Generator) Email() string {
	g.counter++
	return fmt.Sprintf("test%d@example.com", g.counter)
}

// Username generates a unique test username.
func (g *Generator) Username() string {
	g.counter++
	return fmt.Sprintf("user%d", g.counter)
}

// UUID generates a simple test UUID-like string.
func (g *Generator) UUID() string {
	g.counter++
	return fmt.Sprintf("test-uuid-%d", g.counter)
}

// String generates a random-ish test string with prefix.
func (g *Generator) String(prefix string) string {
	g.counter++
	return fmt.Sprintf("%s-%d", prefix, g.counter)
}
