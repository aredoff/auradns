package rules

import (
	"testing"

	"github.com/auradns/auradns/internal/db"
	"github.com/auradns/auradns/pkg/policy"
)

func TestBuildPolicyDefaultDeny(t *testing.T) {
	rules := []db.Rule{
		{ID: 1, Action: db.RuleActionAllow, Position: 0, Enabled: true, Patterns: []string{"google.com"}},
	}
	settings := &db.Settings{DefaultAction: db.DefaultActionDeny}

	p := BuildPolicy(rules, settings)
	if p.DefaultAction != policy.ActionDeny {
		t.Fatalf("expected deny default, got %s", p.DefaultAction)
	}
	if len(p.Rules) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(p.Rules))
	}
}

func TestBuildPolicySortByPosition(t *testing.T) {
	rules := []db.Rule{
		{ID: 2, Action: db.RuleActionDeny, Position: 1, Enabled: true, Patterns: []string{"b.com"}},
		{ID: 1, Action: db.RuleActionAllow, Position: 0, Enabled: true, Patterns: []string{"a.com"}},
	}

	p := BuildPolicy(rules, nil)
	if p.Rules[0].ID != 1 || p.Rules[1].ID != 2 {
		t.Fatalf("unexpected order: %+v", p.Rules)
	}
}
