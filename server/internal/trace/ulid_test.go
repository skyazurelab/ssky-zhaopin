package trace

import "testing"

func TestNewULIDIsValidAndUnique(t *testing.T) {
	seen := make(map[string]struct{}, 1000)
	for i := 0; i < 1000; i++ {
		id := New()
		if len(id) != 26 {
			t.Fatalf("id %q length = %d, want 26", id, len(id))
		}
		if !Valid(id) {
			t.Fatalf("id %q should be valid", id)
		}
		if _, exists := seen[id]; exists {
			t.Fatalf("duplicate id %q", id)
		}
		seen[id] = struct{}{}
	}
}

func TestValidRejectsBadInput(t *testing.T) {
	cases := []string{
		"",
		"01J8X",
		"01J8X00000000000000000000",
		"81J8X00000000000000000000", // 首字符超过 7
		"01J8X0000000000000000000I", // I 不在字母表
	}
	for _, value := range cases {
		if Valid(value) {
			t.Fatalf("%q should be invalid", value)
		}
	}
}

func TestIDsAreLexicographicallyIncreasing(t *testing.T) {
	previous := New()
	for i := 0; i < 100; i++ {
		current := New()
		if current <= previous {
			t.Fatalf("id %q should be greater than %q", current, previous)
		}
		previous = current
	}
}
