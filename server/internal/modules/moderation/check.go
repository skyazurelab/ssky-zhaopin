package moderation

import (
	"context"

	repo "recruit/server/internal/repository/moderation"
)

// BlockedHits 返回文本中命中的启用高危词（level=block），按词去重。
// 供简历等业务域在落库前做前置校验；查询失败由调用方按内部错误处理。
func BlockedHits(ctx context.Context, texts ...string) ([]string, error) {
	words, err := repo.EnabledWords(ctx)
	if err != nil {
		return nil, err
	}
	haystacks := make([][]rune, 0, len(texts))
	for _, text := range texts {
		if text != "" {
			haystacks = append(haystacks, []rune(text))
		}
	}
	hits := make([]string, 0)
	if len(words) == 0 || len(haystacks) == 0 {
		return hits, nil
	}
	seen := make(map[string]bool, len(words))
	for _, word := range words {
		if word.Level != "block" || seen[word.Keyword] {
			continue
		}
		needle := []rune(word.Keyword)
		if len(needle) == 0 {
			continue
		}
		for _, haystack := range haystacks {
			if len(locate(haystack, needle)) > 0 {
				hits = append(hits, word.Keyword)
				seen[word.Keyword] = true
				break
			}
		}
	}
	return hits, nil
}
