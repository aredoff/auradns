package policy

import "testing"

func TestEvaluateAllowBeforeDeny(t *testing.T) {
	p := Policy{
		Rules: []Rule{
			{ID: 1, Action: ActionAllow, Position: 0, Enabled: true, Patterns: []string{"www.tiktok.com"}},
			{ID: 2, Action: ActionDeny, Position: 1, Enabled: true, Patterns: []string{"*.tiktok.com"}},
		},
	}

	got := Evaluate("www.tiktok.com", p)
	if got.Action != ActionAllow {
		t.Fatalf("expected allow, got %s", got.Action)
	}
	if got.Match == nil || got.Match.RuleID != 1 {
		t.Fatalf("expected rule 1 match, got %+v", got.Match)
	}
}

func TestEvaluateDenyBlocks(t *testing.T) {
	p := Policy{
		Rules: []Rule{
			{ID: 1, Action: ActionDeny, Position: 0, Enabled: true, Patterns: []string{"*.tiktok.com"}},
		},
	}

	got := Evaluate("api.tiktok.com", p)
	if got.Action != ActionDeny {
		t.Fatalf("expected deny, got %s", got.Action)
	}
}

func TestEvaluateDefaultAllow(t *testing.T) {
	p := Policy{
		Rules: []Rule{
			{ID: 1, Action: ActionDeny, Position: 0, Enabled: true, Patterns: []string{"*.tiktok.com"}},
		},
	}

	got := Evaluate("google.com", p)
	if got.Action != ActionAllow {
		t.Fatalf("expected allow, got %s", got.Action)
	}
	if got.Match != nil {
		t.Fatalf("expected no match, got %+v", got.Match)
	}
}

func TestEvaluateDefaultDeny(t *testing.T) {
	p := Policy{
		DefaultAction: ActionDeny,
		Rules: []Rule{
			{ID: 1, Action: ActionAllow, Position: 0, Enabled: true, Patterns: []string{"google.com"}},
		},
	}

	got := Evaluate("google.com", p)
	if got.Action != ActionAllow {
		t.Fatalf("expected allow, got %s", got.Action)
	}

	got = Evaluate("facebook.com", p)
	if got.Action != ActionDeny {
		t.Fatalf("expected deny, got %s", got.Action)
	}
}

func TestEvaluateBlockAllWithExceptions(t *testing.T) {
	p := Policy{
		DefaultAction: ActionDeny,
		Rules: []Rule{
			{ID: 1, Action: ActionAllow, Position: 0, Enabled: true, Patterns: []string{"*.by", "google.com", "*.google.com"}},
			{ID: 2, Action: ActionDeny, Position: 1, Enabled: true, Patterns: []string{"*"}},
		},
	}

	cases := []struct {
		domain string
		action Action
	}{
		{"www.google.com", ActionAllow},
		{"google.com", ActionAllow},
		{"mail.by", ActionAllow},
		{"facebook.com", ActionDeny},
	}

	for _, tc := range cases {
		got := Evaluate(tc.domain, p)
		if got.Action != tc.action {
			t.Fatalf("%s: expected %s, got %s", tc.domain, tc.action, got.Action)
		}
	}
}

func TestEvaluateMultiplePatterns(t *testing.T) {
	p := Policy{
		Rules: []Rule{
			{ID: 1, Action: ActionDeny, Position: 0, Enabled: true, Patterns: []string{"*ads*", "tracker.example.com"}},
		},
	}

	got := Evaluate("ads.example.com", p)
	if got.Action != ActionDeny {
		t.Fatalf("expected deny, got %s", got.Action)
	}
}

func TestNormalizePatternGlob(t *testing.T) {
	got, err := NormalizePattern("*.Example.COM.")
	if err != nil {
		t.Fatal(err)
	}
	if got != "*.example.com" {
		t.Fatalf("got %q", got)
	}
}

func TestNormalizePatternsDedup(t *testing.T) {
	got, err := NormalizePatterns([]string{"*.Example.com", "*.example.com", "  ads  "})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 patterns, got %v", got)
	}
}
