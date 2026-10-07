package baseline

import "strings"

type RuleSet struct {
	Allowlist []string
	Blocklist []string
}

func (r RuleSet) Blocked(host string) (string, bool) {
	return matchAny(r.Blocklist, host)
}

func (r RuleSet) Allowed(host string) (string, bool) {
	return matchAny(r.Allowlist, host)
}

func matchAny(patterns []string, host string) (string, bool) {
	for _, p := range patterns {
		if matchesPattern(host, p) {
			return p, true
		}
	}
	return "", false
}

func matchesPattern(host, pattern string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	pattern = strings.ToLower(strings.TrimPrefix(pattern, "*."))
	return host == pattern || strings.HasSuffix(host, "."+pattern)
}
