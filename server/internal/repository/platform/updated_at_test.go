package platform

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

func TestInjectUpdatedAtPreservesExplicit(t *testing.T) {
	explicit := "2024-06-15 10:30:00"
	for name, data := range map[string]any{
		"map[string]any": map[string]any{"title": "x", "updated_at": explicit},
		"g.Map":          g.Map{"title": "x", "updated_at": explicit},
	} {
		injectUpdatedAt(data)
		got, ok := data.(map[string]any)["updated_at"].(string)
		if !ok || got != explicit {
			t.Fatalf("%s: explicit updated_at changed to %#v, want %q", name, data, explicit)
		}
	}
}

func TestInjectUpdatedAtFillsMissingAndNil(t *testing.T) {
	before := time.Now().UTC().Add(-time.Second)
	cases := map[string]any{
		"missing": map[string]any{"title": "x"},
		"nil":     g.Map{"title": "x", "updated_at": nil},
	}
	for name, data := range cases {
		injectUpdatedAt(data)
		got, ok := data.(map[string]any)["updated_at"].(string)
		if !ok {
			t.Fatalf("%s: updated_at not filled: %#v", name, data)
		}
		ts, err := time.ParseInLocation(dbTimeLayout, got, time.UTC)
		if err != nil {
			t.Fatalf("%s: updated_at %q is not layout %q: %v", name, got, dbTimeLayout, err)
		}
		if ts.Before(before) || ts.After(time.Now().UTC().Add(time.Second)) {
			t.Fatalf("%s: updated_at %q not within expected range", name, got)
		}
	}
}
