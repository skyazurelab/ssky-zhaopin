package bootstrap

import (
	"reflect"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"
)

func TestRegisterDuplicatePanics(t *testing.T) {
	registry := New()
	registry.Register("auth", func(*ghttp.RouterGroup) {})

	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("duplicate registration should panic")
		}
	}()
	registry.Register("auth", func(*ghttp.RouterGroup) {})
}

func TestBuildKeepsRegistrationOrder(t *testing.T) {
	registry := New()
	var order []string
	registry.Register("auth", func(*ghttp.RouterGroup) { order = append(order, "auth") })
	registry.Register("jobpost", func(*ghttp.RouterGroup) { order = append(order, "jobpost") })
	registry.Register("health", func(*ghttp.RouterGroup) { order = append(order, "health") })

	registry.Build(nil)

	want := []string{"auth", "jobpost", "health"}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("build order = %v, want %v", order, want)
	}
	if names := registry.Names(); !reflect.DeepEqual(names, want) {
		t.Fatalf("names = %v, want %v", names, want)
	}
}

func TestRegisterRejectsEmptyNameAndNilFunc(t *testing.T) {
	registry := New()
	assertPanics(t, func() { registry.Register("", func(*ghttp.RouterGroup) {}) })
	assertPanics(t, func() { registry.Register("auth", nil) })
}

func assertPanics(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	fn()
}
