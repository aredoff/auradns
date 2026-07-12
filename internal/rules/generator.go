package rules

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"

	"github.com/auradns/auradns/internal/db"
	"github.com/auradns/auradns/pkg/policy"
)

type Generator struct {
	rulesDir string
}

func NewGenerator(rulesDir string) *Generator {
	return &Generator{rulesDir: rulesDir}
}

func (g *Generator) Sync(rules []db.Rule, settings *db.Settings) error {
	if err := os.MkdirAll(g.rulesDir, 0o755); err != nil {
		return err
	}
	p := BuildPolicy(rules, settings)
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(g.rulesDir, "policy.json")
	return os.WriteFile(path, data, 0o644)
}

func BuildPolicy(rules []db.Rule, settings *db.Settings) policy.Policy {
	out := make([]policy.Rule, 0, len(rules))
	for _, item := range rules {
		patterns := item.Patterns
		if patterns == nil {
			patterns = []string{}
		}
		out = append(out, policy.Rule{
			ID:       item.ID,
			Action:   policy.Action(item.Action),
			Position: item.Position,
			Enabled:  item.Enabled,
			Patterns: patterns,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Position == out[j].Position {
			return out[i].ID < out[j].ID
		}
		return out[i].Position < out[j].Position
	})

	defaultAction := policy.ActionAllow
	if settings != nil && settings.DefaultAction == db.DefaultActionDeny {
		defaultAction = policy.ActionDeny
	}

	return policy.Policy{
		DefaultAction: defaultAction,
		Rules:         out,
	}
}
