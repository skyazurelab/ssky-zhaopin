package authn

import (
	"encoding/json"
	"sort"
	"strings"
)

// ParsePermissionJSON 解析 admin_role.permission_json。
// 兼容两种历史格式：字符串数组，或 {"permissions":[...]} / {code:true} 对象。
// 解析失败或 JSON 为空时返回空集合；结果已去重并按字典序排序。
func ParsePermissionJSON(raw *string) []string {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return []string{}
	}
	var value any
	if err := json.Unmarshal([]byte(*raw), &value); err != nil {
		return []string{}
	}

	seen := make(map[string]struct{})
	var out []string
	collect := func(item any) {
		text, ok := item.(string)
		if !ok || text == "" {
			return
		}
		if _, exists := seen[text]; exists {
			return
		}
		seen[text] = struct{}{}
		out = append(out, text)
	}

	switch typed := value.(type) {
	case []any:
		for _, item := range typed {
			collect(item)
		}
	case map[string]any:
		if nested, ok := typed["permissions"]; ok {
			if list, ok := nested.([]any); ok {
				for _, item := range list {
					collect(item)
				}
			}
		} else {
			for code, enabled := range typed {
				if flag, ok := enabled.(bool); ok && flag {
					collect(code)
				}
			}
		}
	}
	sort.Strings(out)
	return out
}
