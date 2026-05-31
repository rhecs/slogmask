package slogmask

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestString(t *testing.T) {
	got := String("phone=13800138000 email=alice@example.com id=110101199003071234 card=6222020202020202020 token=Bearer abcdefghijklmnopqrstuvwxyz")
	for _, leaked := range []string{
		"13800138000",
		"alice@example.com",
		"110101199003071234",
		"6222020202020202020",
		"abcdefghijklmnopqrstuvwxyz",
	} {
		if strings.Contains(got, leaked) {
			t.Fatalf("expected %q to be redacted from %q", leaked, got)
		}
	}
	if !strings.Contains(got, "138****8000") {
		t.Fatalf("expected mobile redaction, got %q", got)
	}
}

func TestMap(t *testing.T) {
	m := New()
	got := m.Map(map[string]any{
		"name":     "Alice",
		"password": "secret",
		"profile": map[string]any{
			"email": "alice@example.com",
		},
	})

	if got["password"] != defaultMask {
		t.Fatalf("expected password to be fully redacted, got %#v", got["password"])
	}
	profile := got["profile"].(map[string]any)
	if strings.Contains(profile["email"].(string), "alice") {
		t.Fatalf("expected nested email to be redacted, got %#v", profile["email"])
	}
}

func TestStruct(t *testing.T) {
	type User struct {
		Name       string `json:"name"`
		Password   string `json:"password"`
		Phone      string `json:"phone"`
		unexported string
	}

	got := New().Value(User{
		Name:       "Alice",
		Password:   "secret",
		Phone:      "13800138000",
		unexported: "hidden",
	}).(map[string]any)

	if got["password"] != defaultMask {
		t.Fatalf("expected password to be redacted, got %#v", got["password"])
	}
	if got["phone"] != "138****8000" {
		t.Fatalf("expected phone redaction, got %#v", got["phone"])
	}
	if _, ok := got["unexported"]; ok {
		t.Fatal("expected unexported field to be skipped")
	}
}

func TestJSON(t *testing.T) {
	got, err := JSON([]byte(`{"authorization":"Bearer abcdefghijklmnopqrstuvwxyz","user":{"email":"alice@example.com"}}`))
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(got, &out); err != nil {
		t.Fatal(err)
	}
	if out["authorization"] != defaultMask {
		t.Fatalf("expected authorization to be redacted, got %s", got)
	}
	user := out["user"].(map[string]any)
	if strings.Contains(user["email"].(string), "alice") {
		t.Fatalf("expected email to be redacted, got %s", got)
	}
}

func TestJSONString(t *testing.T) {
	got, err := New().JSONString(`{"phone":"13800138000","password":"secret"}`)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "13800138000") || strings.Contains(got, "secret") {
		t.Fatalf("expected JSON string to be redacted, got %s", got)
	}
	if !strings.Contains(got, "138****8000") {
		t.Fatalf("expected phone to be partially redacted, got %s", got)
	}
}

func TestCustomRule(t *testing.T) {
	m := New(WithRule(Rule{
		Name:    "order",
		Pattern: regexpMustCompile(`ORD-\d{6}`),
		Mask: func(s string) string {
			return "ORD-****"
		},
	}))

	got := m.String("order=ORD-123456")
	if got != "order=ORD-****" {
		t.Fatalf("unexpected custom rule result: %q", got)
	}
}

func TestCustomSensitiveKey(t *testing.T) {
	got := New(WithSensitiveKeys("session_id")).Map(map[string]any{
		"session_id": "abc",
		"user":       "alice",
	})

	if got["session_id"] != defaultMask {
		t.Fatalf("expected custom sensitive key to be redacted, got %#v", got["session_id"])
	}
	if got["user"] != "alice" {
		t.Fatalf("expected normal key to stay visible, got %#v", got["user"])
	}
}

func TestShortSensitiveKeysDoNotOvermatch(t *testing.T) {
	got := New().Map(map[string]any{
		"task_id": "task-123",
		"ak":      "real-access-key",
	})

	if got["task_id"] != "task-123" {
		t.Fatalf("expected task_id to stay visible, got %#v", got["task_id"])
	}
	if got["ak"] != defaultMask {
		t.Fatalf("expected ak to be redacted, got %#v", got["ak"])
	}
}

func BenchmarkString(b *testing.B) {
	input := "phone=13800138000 email=alice@example.com token=Bearer abcdefghijklmnopqrstuvwxyz"
	m := New()
	for i := 0; i < b.N; i++ {
		_ = m.String(input)
	}
}
