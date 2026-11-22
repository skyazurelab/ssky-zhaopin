// Package bootstrap 提供模块路由自注册机制，避免 T2/T3 并行修改 cmd/ 或本包。
//
// 模块在自己的 init() 中注册：
//
//	func init() {
//	    bootstrap.Register("auth", Register)
//	}
//
// cmd 只做空导入 _ "recruit/server/internal/modules/auth"，再调用 bootstrap.Build(group)。
package bootstrap

import (
	"fmt"
	"sync"

	"github.com/gogf/gf/v2/net/ghttp"
)

// RegisterFunc 是模块路由注册函数，拿到已装配中间件的路由组。
type RegisterFunc func(r *ghttp.RouterGroup)

type entry struct {
	name string
	fn   RegisterFunc
}

// Registry 是注册表。测试可创建独立实例，生产使用包级默认实例。
type Registry struct {
	mu      sync.Mutex
	entries []entry
	names   map[string]struct{}
}

// New 创建空注册表。
func New() *Registry {
	return &Registry{names: make(map[string]struct{})}
}

var defaultRegistry = New()

// Register 使用默认注册表注册模块路由。重复名字直接 panic，启动期快速失败。
func Register(name string, fn RegisterFunc) {
	defaultRegistry.Register(name, fn)
}

// Build 按注册顺序把模块路由装配到路由组。
func Build(r *ghttp.RouterGroup) {
	defaultRegistry.Build(r)
}

// Register 注册一个模块。name 为空、fn 为空或名字重复时 panic。
func (r *Registry) Register(name string, fn RegisterFunc) {
	if name == "" {
		panic("bootstrap: register name cannot be empty")
	}
	if fn == nil {
		panic("bootstrap: register function cannot be nil for " + name)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.names[name]; exists {
		panic(fmt.Sprintf("bootstrap: duplicate module registration %q", name))
	}
	r.names[name] = struct{}{}
	r.entries = append(r.entries, entry{name: name, fn: fn})
}

// Build 按注册顺序执行注册函数。
func (r *Registry) Build(group *ghttp.RouterGroup) {
	r.mu.Lock()
	entries := make([]entry, len(r.entries))
	copy(entries, r.entries)
	r.mu.Unlock()

	for _, item := range entries {
		item.fn(group)
	}
}

// Names 返回按注册顺序排列的模块名，便于启动日志与测试。
func (r *Registry) Names() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	names := make([]string, len(r.entries))
	for i, item := range r.entries {
		names[i] = item.name
	}
	return names
}
