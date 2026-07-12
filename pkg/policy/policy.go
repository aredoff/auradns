package policy

type Action string

const (
	ActionAllow Action = "allow"
	ActionDeny  Action = "deny"
)

type Rule struct {
	ID       int64    `json:"id"`
	Action   Action   `json:"action"`
	Position int      `json:"position"`
	Enabled  bool     `json:"enabled"`
	Patterns []string `json:"patterns"`
}

type Policy struct {
	DefaultAction Action `json:"default_action,omitempty"`
	Rules         []Rule `json:"rules"`
}

type Match struct {
	RuleID  int64  `json:"rule_id"`
	Action  Action `json:"action"`
	Pattern string `json:"pattern"`
}

type Result struct {
	Domain string `json:"domain"`
	Action Action `json:"action"`
	Match  *Match `json:"match,omitempty"`
}
