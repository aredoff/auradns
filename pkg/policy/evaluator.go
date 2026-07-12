package policy

func Evaluate(domain string, p Policy) Result {
	domain = NormalizeDomain(domain)
	defaultAction := p.DefaultAction
	if defaultAction == "" {
		defaultAction = ActionAllow
	}
	result := Result{Domain: domain, Action: defaultAction}

	for _, rule := range p.Rules {
		if !rule.Enabled {
			continue
		}
		if m := matchRule(domain, rule); m != nil {
			result.Action = rule.Action
			result.Match = m
			return result
		}
	}

	return result
}

func matchRule(domain string, rule Rule) *Match {
	for _, pattern := range rule.Patterns {
		if matchGlob(pattern, domain) {
			return &Match{
				RuleID:  rule.ID,
				Action:  rule.Action,
				Pattern: pattern,
			}
		}
	}
	return nil
}

func IsBlocked(domain string, p Policy) bool {
	return Evaluate(domain, p).Action == ActionDeny
}
