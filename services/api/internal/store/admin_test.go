package store

import (
	"encoding/json"
	"strings"
	"testing"
)

func testTable() Table {
	return Table{
		Name:       "users",
		PrimaryKey: "id",
		Columns: []Column{
			{Name: "id", Type: "uuid", PrimaryKey: true, ReadOnly: true, HasDefault: true},
			{Name: "email", Type: "text"},
			{Name: "password_hash", Type: "text", Hidden: true},
			{Name: "role", Type: "user_role"},
			{Name: "telegram_chat_id", Type: "bigint", Nullable: true},
			{Name: "created_at", Type: "timestamp with time zone", ReadOnly: true, HasDefault: true},
		},
	}
}

func TestPrepareWrite(t *testing.T) {
	tbl := testTable()
	cols, args, casts, err := tbl.prepareWrite(map[string]any{
		"email":            "a@b.c",
		"telegram_chat_id": json.Number("9007199254740993"),
		"role":             nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(cols, ",") != `"email","role","telegram_chat_id"` {
		t.Fatalf("cols = %v", cols)
	}
	if casts[2] != "$3::text::bigint" {
		t.Fatalf("casts = %v", casts)
	}
	if v := args[2].(*string); *v != "9007199254740993" {
		t.Fatalf("bigint precision lost: %s", *v)
	}
	if args[1].(*string) != nil {
		t.Fatal("nil must map to NULL")
	}
}

func TestPrepareWriteRejectsBadColumns(t *testing.T) {
	tbl := testTable()
	for _, bad := range []string{"id", "created_at", "nope", `email"; DROP TABLE users; --`} {
		if _, _, _, err := tbl.prepareWrite(map[string]any{bad: "x"}); err == nil {
			t.Fatalf("column %q must be rejected", bad)
		}
	}
}

func TestIdentQuoting(t *testing.T) {
	if got := ident(`we"ird`); got != `"we""ird"` {
		t.Fatalf("ident = %s", got)
	}
	if got := escapeLike(`50%_\`); got != `50\%\_\\` {
		t.Fatalf("escapeLike = %s", got)
	}
}

func TestDecodeRowHidesSecrets(t *testing.T) {
	r, err := decodeRow([]byte(`{"id":"1","password_hash":"x","telegram_chat_id":9007199254740993}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := r["password_hash"]; ok {
		t.Fatal("password_hash must be removed")
	}
	if r["telegram_chat_id"].(json.Number).String() != "9007199254740993" {
		t.Fatal("bigint precision lost")
	}
}
