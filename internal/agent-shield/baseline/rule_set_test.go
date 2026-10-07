package baseline

import "testing"

func TestMatchesPattern(t *testing.T) {
	cases := []struct {
		name    string
		host    string
		pattern string
		want    bool
	}{
		{"exact match", "evil.com", "evil.com", true},
		{"subdomain of plain pattern", "a.evil.com", "evil.com", true},
		{"deep subdomain", "a.b.evil.com", "evil.com", true},
		{"explicit wildcard matches subdomain", "a.evil.com", "*.evil.com", true},
		{"explicit wildcard matches bare domain too", "evil.com", "*.evil.com", true},
		{"suffix lookalike must not match", "notevil.com", "evil.com", false},
		{"unrelated domain", "good.com", "evil.com", false},
		{"case insensitive", "EVIL.com", "evil.com", true},
		{"trailing dot on host is ignored", "evil.com.", "evil.com", true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := matchesPattern(c.host, c.pattern)
			if got != c.want {
				t.Errorf("matchesPattern(%q, %q) = %v, want %v", c.host, c.pattern, got, c.want)
			}
		})
	}
}

func TestRuleSet_BlockedAllowed(t *testing.T) {
	rules := RuleSet{
		Allowlist: []string{"*.github.com", "api.anthropic.com"},
		Blocklist: []string{"*.pastebin.com"},
	}

	if _, ok := rules.Blocked("raw.pastebin.com"); !ok {
		t.Error("expected raw.pastebin.com to be blocked")
	}
	if _, ok := rules.Blocked("github.com"); ok {
		t.Error("github.com should not be blocked")
	}
	if _, ok := rules.Allowed("sub.github.com"); !ok {
		t.Error("expected sub.github.com to be allowed")
	}
	if _, ok := rules.Allowed("evil.com"); ok {
		t.Error("evil.com should not be allowed")
	}
}
