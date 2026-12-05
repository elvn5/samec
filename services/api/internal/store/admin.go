package store

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Admin is a generic, catalog-driven data browser for the admin panel.
// Table and column names are never taken from user input directly: they are
// validated against pg_catalog and then quoted with pgx.Identifier.
type Admin struct {
	pool *pgxpool.Pool
}

func NewAdmin(pool *pgxpool.Pool) *Admin { return &Admin{pool: pool} }

var (
	hiddenTables  = map[string]bool{"schema_migrations": true}
	hiddenColumns = map[string]bool{"password_hash": true, "token_hash": true, "refresh_token_hash": true, "previous_token_hash": true}
	// Managed by the database (defaults/triggers); not editable from the panel.
	readOnlyColumns = map[string]bool{"id": true, "created_at": true, "updated_at": true}
)

type Column struct {
	Name       string   `json:"name"`
	Type       string   `json:"type"`
	Nullable   bool     `json:"nullable"`
	HasDefault bool     `json:"hasDefault"`
	PrimaryKey bool     `json:"primaryKey"`
	Hidden     bool     `json:"hidden"`
	ReadOnly   bool     `json:"readOnly"`
	EnumValues []string `json:"enumValues,omitempty"`
}

type Table struct {
	Name        string   `json:"name"`
	PrimaryKey  string   `json:"primaryKey"` // empty => table is read-only in the panel
	RowEstimate int64    `json:"rowEstimate"`
	Columns     []Column `json:"columns"`
}

func (t Table) column(name string) (Column, bool) {
	for _, c := range t.Columns {
		if c.Name == name {
			return c, true
		}
	}
	return Column{}, false
}

func (t Table) visibleColumns() []Column {
	var out []Column
	for _, c := range t.Columns {
		if !c.Hidden {
			out = append(out, c)
		}
	}
	return out
}

const tablesSQL = `
SELECT c.relname::text,
       greatest(c.reltuples, 0)::bigint,
       a.attname::text,
       format_type(a.atttypid, a.atttypmod),
       NOT a.attnotnull,
       (a.atthasdef OR a.attidentity <> ''),
       coalesce((SELECT true FROM pg_index i
                 WHERE i.indrelid = c.oid AND i.indisprimary AND i.indnatts = 1 AND a.attnum = ANY(i.indkey)), false),
       coalesce((SELECT array_agg(e.enumlabel::text ORDER BY e.enumsortorder) FROM pg_enum e WHERE e.enumtypid = a.atttypid), '{}'::text[])
FROM pg_class c
JOIN pg_namespace n ON n.oid = c.relnamespace
JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped
WHERE n.nspname = 'public' AND c.relkind IN ('r', 'p')
ORDER BY c.relname, a.attnum`

// Tables returns all browsable tables with their columns.
func (a *Admin) Tables(ctx context.Context) ([]Table, error) {
	rows, err := a.pool.Query(ctx, tablesSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byName := map[string]*Table{}
	var order []string
	for rows.Next() {
		var tbl string
		var est int64
		var c Column
		if err := rows.Scan(&tbl, &est, &c.Name, &c.Type, &c.Nullable, &c.HasDefault, &c.PrimaryKey, &c.EnumValues); err != nil {
			return nil, err
		}
		if hiddenTables[tbl] {
			continue
		}
		t, ok := byName[tbl]
		if !ok {
			t = &Table{Name: tbl, RowEstimate: est}
			byName[tbl] = t
			order = append(order, tbl)
		}
		c.Hidden = hiddenColumns[c.Name]
		c.ReadOnly = c.PrimaryKey || (readOnlyColumns[c.Name] && c.HasDefault)
		if c.PrimaryKey {
			t.PrimaryKey = c.Name
		}
		t.Columns = append(t.Columns, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Strings(order)
	out := make([]Table, 0, len(order))
	for _, n := range order {
		out = append(out, *byName[n])
	}
	return out, nil
}

func (a *Admin) Table(ctx context.Context, name string) (Table, error) {
	tables, err := a.Tables(ctx)
	if err != nil {
		return Table{}, err
	}
	for _, t := range tables {
		if t.Name == name {
			return t, nil
		}
	}
	return Table{}, ErrNotFound
}

type ListParams struct {
	Page  int    // 1-based
	Limit int    // 1..200
	Sort  string // column name
	Desc  bool
	Query string // case-insensitive substring over visible columns
}

type Row = map[string]any

func ident(name string) string { return pgx.Identifier{name}.Sanitize() }

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func (a *Admin) Rows(ctx context.Context, t Table, p ListParams) ([]Row, int64, error) {
	if p.Limit < 1 || p.Limit > 200 {
		p.Limit = 50
	}
	if p.Page < 1 {
		p.Page = 1
	}

	var where string
	var args []any
	if q := strings.TrimSpace(p.Query); q != "" {
		var conds []string
		for _, c := range t.visibleColumns() {
			conds = append(conds, fmt.Sprintf("t.%s::text ILIKE $1", ident(c.Name)))
		}
		if len(conds) > 0 {
			where = " WHERE (" + strings.Join(conds, " OR ") + ")"
			args = append(args, "%"+escapeLike(q)+"%")
		}
	}

	from := " FROM " + ident(t.Name) + " t" + where

	var total int64
	if err := a.pool.QueryRow(ctx, "SELECT count(*)"+from, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	orderBy := ""
	sortCol := p.Sort
	if c, ok := t.column(sortCol); !ok || c.Hidden {
		sortCol = t.PrimaryKey
		if _, ok := t.column("created_at"); ok {
			sortCol, p.Desc = "created_at", true
		}
	}
	if sortCol != "" {
		dir := "ASC"
		if p.Desc {
			dir = "DESC"
		}
		orderBy = fmt.Sprintf(" ORDER BY t.%s %s NULLS LAST", ident(sortCol), dir)
	}

	n := len(args)
	sql := fmt.Sprintf("SELECT to_jsonb(t)%s%s LIMIT $%d OFFSET $%d", from, orderBy, n+1, n+2)
	args = append(args, p.Limit, (p.Page-1)*p.Limit)

	rows, err := a.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Row{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, 0, err
		}
		r, err := decodeRow(raw)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, r)
	}
	return out, total, rows.Err()
}

func (a *Admin) Get(ctx context.Context, t Table, id string) (Row, error) {
	pk, err := t.pk()
	if err != nil {
		return nil, err
	}
	var raw []byte
	err = a.pool.QueryRow(ctx,
		fmt.Sprintf("SELECT to_jsonb(t) FROM %s t WHERE t.%s = $1::text::%s", ident(t.Name), ident(pk.Name), pk.Type), id,
	).Scan(&raw)
	if err != nil {
		return nil, mapErr(err)
	}
	return decodeRow(raw)
}

// Insert creates a row. values keys must be writable columns; values are cast from text by Postgres.
func (a *Admin) Insert(ctx context.Context, t Table, values map[string]any) (Row, error) {
	cols, args, casts, err := t.prepareWrite(values)
	if err != nil {
		return nil, err
	}
	var sql string
	if len(cols) == 0 {
		sql = fmt.Sprintf("INSERT INTO %s AS t DEFAULT VALUES RETURNING to_jsonb(t)", ident(t.Name))
	} else {
		sql = fmt.Sprintf("INSERT INTO %s AS t (%s) VALUES (%s) RETURNING to_jsonb(t)",
			ident(t.Name), strings.Join(cols, ", "), strings.Join(casts, ", "))
	}
	var raw []byte
	if err := a.pool.QueryRow(ctx, sql, args...).Scan(&raw); err != nil {
		return nil, writeErr(err)
	}
	return decodeRow(raw)
}

func (a *Admin) Update(ctx context.Context, t Table, id string, values map[string]any) (Row, error) {
	pk, err := t.pk()
	if err != nil {
		return nil, err
	}
	cols, args, casts, err := t.prepareWrite(values)
	if err != nil {
		return nil, err
	}
	if len(cols) == 0 {
		return a.Get(ctx, t, id)
	}
	sets := make([]string, len(cols))
	for i := range cols {
		sets[i] = cols[i] + " = " + casts[i]
	}
	args = append(args, id)
	sql := fmt.Sprintf("UPDATE %s t SET %s WHERE t.%s = $%d::text::%s RETURNING to_jsonb(t)",
		ident(t.Name), strings.Join(sets, ", "), ident(pk.Name), len(args), pk.Type)
	var raw []byte
	if err := a.pool.QueryRow(ctx, sql, args...).Scan(&raw); err != nil {
		return nil, writeErr(err)
	}
	return decodeRow(raw)
}

func (a *Admin) Delete(ctx context.Context, t Table, id string) error {
	pk, err := t.pk()
	if err != nil {
		return err
	}
	tag, err := a.pool.Exec(ctx,
		fmt.Sprintf("DELETE FROM %s t WHERE t.%s = $1::text::%s", ident(t.Name), ident(pk.Name), pk.Type), id)
	if err != nil {
		return writeErr(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ValidationError is returned for bad input (unknown/read-only columns).
type ValidationError struct{ Msg string }

func (e ValidationError) Error() string { return e.Msg }

func (t Table) pk() (Column, error) {
	if t.PrimaryKey == "" {
		return Column{}, ValidationError{"table has no single-column primary key; it is read-only"}
	}
	c, _ := t.column(t.PrimaryKey)
	return c, nil
}

// prepareWrite validates column names and returns quoted names, text args and casts.
// Hidden columns are allowed here: the HTTP layer strips them from client input and
// only sets them itself (e.g. password -> password_hash).
func (t Table) prepareWrite(values map[string]any) (cols []string, args []any, casts []string, err error) {
	names := make([]string, 0, len(values))
	for k := range values {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, name := range names {
		c, ok := t.column(name)
		if !ok {
			return nil, nil, nil, ValidationError{fmt.Sprintf("unknown column %q", name)}
		}
		if c.ReadOnly {
			return nil, nil, nil, ValidationError{fmt.Sprintf("column %q is read-only", name)}
		}
		v, err := toText(values[name])
		if err != nil {
			return nil, nil, nil, ValidationError{fmt.Sprintf("column %q: %v", name, err)}
		}
		args = append(args, v)
		cols = append(cols, ident(name))
		casts = append(casts, fmt.Sprintf("$%d::text::%s", len(args), c.Type))
	}
	return cols, args, casts, nil
}

// toText converts a decoded JSON value to its Postgres text representation (nil => NULL).
func toText(v any) (*string, error) {
	var s string
	switch x := v.(type) {
	case nil:
		return nil, nil
	case string:
		s = x
	case json.Number:
		s = x.String()
	case float64:
		s = strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		s = strconv.FormatBool(x)
	case map[string]any, []any:
		b, err := json.Marshal(x)
		if err != nil {
			return nil, err
		}
		s = string(b)
	default:
		return nil, fmt.Errorf("unsupported value type %T", v)
	}
	return &s, nil
}

func decodeRow(raw []byte) (Row, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber() // keep bigint precision
	var r Row
	if err := dec.Decode(&r); err != nil {
		return nil, err
	}
	for k := range r {
		if hiddenColumns[k] {
			delete(r, k)
		}
	}
	return r, nil
}

// writeErr keeps *pgconn.PgError intact so the admin sees the real constraint/cast message.
func writeErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// PgErrorMessage extracts a human-readable Postgres error (constraint violation, bad cast...).
func PgErrorMessage(err error) (string, bool) {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return "", false
	}
	msg := pgErr.Message
	if pgErr.Detail != "" {
		msg += ": " + pgErr.Detail
	}
	return msg, true
}

// IsHiddenColumn reports whether a column must never be accepted from clients.
func IsHiddenColumn(name string) bool { return hiddenColumns[name] }
