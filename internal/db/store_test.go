package db

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestStoreRuleCRUD(t *testing.T) {
	store := openTestStore(t)

	rule, err := store.CreateRule(RuleActionDeny, []string{"*.tiktok.com", "*ads*"}, "TikTok block")
	if err != nil {
		t.Fatal(err)
	}
	if len(rule.Patterns) != 2 {
		t.Fatalf("expected 2 patterns, got %v", rule.Patterns)
	}

	if rule.Name != "TikTok block" {
		t.Fatalf("expected name TikTok block, got %q", rule.Name)
	}

	enabled := false
	updated, err := store.UpdateRule(rule.ID, nil, nil, &enabled, nil)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Enabled {
		t.Fatalf("unexpected update: %+v", updated)
	}

	rules, err := store.ListRules()
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(rules))
	}

	if err := store.DeleteRule(rule.ID); err != nil {
		t.Fatal(err)
	}
	rules, err = store.ListRules()
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 0 {
		t.Fatalf("expected 0 rules, got %d", len(rules))
	}
}

func TestStoreReorderRules(t *testing.T) {
	store := openTestStore(t)

	first, err := store.CreateRule(RuleActionAllow, []string{"a.com"}, "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.CreateRule(RuleActionDeny, []string{"b.com"}, "")
	if err != nil {
		t.Fatal(err)
	}

	if err := store.ReorderRules([]int64{second.ID, first.ID}); err != nil {
		t.Fatal(err)
	}

	rules, err := store.ListRules()
	if err != nil {
		t.Fatal(err)
	}
	if rules[0].ID != second.ID || rules[1].ID != first.ID {
		t.Fatalf("unexpected order: %+v", rules)
	}
}

func TestStoreSettings(t *testing.T) {
	store := openTestStore(t)

	settings, err := store.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if settings.DefaultAction != DefaultActionDeny {
		t.Fatalf("expected deny default, got %s", settings.DefaultAction)
	}

	if err := store.UpdateSettings(Settings{DefaultAction: DefaultActionAllow}); err != nil {
		t.Fatal(err)
	}
	settings, err = store.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if settings.DefaultAction != DefaultActionAllow {
		t.Fatalf("expected allow, got %s", settings.DefaultAction)
	}
}

func TestStoreMoveRuleToPosition(t *testing.T) {
	store := openTestStore(t)

	first, err := store.CreateRule(RuleActionAllow, []string{"a.com"}, "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.CreateRule(RuleActionDeny, []string{"b.com"}, "")
	if err != nil {
		t.Fatal(err)
	}
	third, err := store.CreateRule(RuleActionDeny, []string{"c.com"}, "")
	if err != nil {
		t.Fatal(err)
	}

	if err := store.MoveRuleToPosition(third.ID, 0); err != nil {
		t.Fatal(err)
	}

	rules, err := store.ListRules()
	if err != nil {
		t.Fatal(err)
	}
	if rules[0].ID != third.ID || rules[1].ID != first.ID || rules[2].ID != second.ID {
		t.Fatalf("unexpected order: %+v", rules)
	}
}

func TestListRulesPage(t *testing.T) {
	store := openTestStore(t)
	for i := 0; i < 5; i++ {
		if _, err := store.CreateRule(RuleActionDeny, []string{"*.example.com"}, ""); err != nil {
			t.Fatal(err)
		}
	}

	page1, total, err := store.ListRulesPage(0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if total != 5 || len(page1) != 2 {
		t.Fatalf("page1: total=%d len=%d", total, len(page1))
	}

	page3, total, err := store.ListRulesPage(4, 2)
	if err != nil {
		t.Fatal(err)
	}
	if total != 5 || len(page3) != 1 {
		t.Fatalf("page3: total=%d len=%d", total, len(page3))
	}
}

func openTestStore(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func TestGetRuleNotFound(t *testing.T) {
	store := openTestStore(t)
	_, err := store.GetRule(999)
	if err == nil || err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}
