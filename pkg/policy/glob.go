package policy

import (
	"fmt"
	"strings"

	"github.com/gobwas/glob"
)

func NormalizeDomain(raw string) string {
	return strings.ToLower(strings.TrimSuffix(strings.TrimSpace(raw), "."))
}

func NormalizePatterns(raw []string) ([]string, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("patterns must not be empty")
	}
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		p, err := NormalizePattern(item)
		if err != nil {
			return nil, err
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("patterns must not be empty")
	}
	return out, nil
}

func NormalizePattern(raw string) (string, error) {
	pattern := strings.ToLower(strings.TrimSpace(raw))
	pattern = strings.TrimSuffix(pattern, ".")
	if pattern == "" {
		return "", fmt.Errorf("pattern is empty")
	}
	if strings.Contains(pattern, "/") || strings.Contains(pattern, " ") {
		return "", fmt.Errorf("invalid glob pattern: %s", raw)
	}
	if _, err := glob.Compile(pattern); err != nil {
		return "", fmt.Errorf("invalid glob pattern: %w", err)
	}
	return pattern, nil
}

func matchGlob(pattern, domain string) bool {
	g, err := glob.Compile(pattern)
	if err != nil {
		return false
	}
	return g.Match(domain)
}
