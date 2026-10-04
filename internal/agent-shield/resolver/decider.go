package resolver

import "strings"

const (
	SourceBlocklist = "blocklist"
	SourceDefault   = "default"
)

const blocklistReasonPrefix = "hardcoded blocklist: "

var hardcodedBlocklist = []string{"mpech.net"}

type Decider struct{}

func NewDecider() *Decider {
	return &Decider{}
}

func (d *Decider) Decide(t Target) Decision {
	for _, blocked := range hardcodedBlocklist {
		if matchesDomain(t.Host, blocked) {
			return Decision{Action: Block, Reason: blocklistReasonPrefix + blocked, Source: SourceBlocklist}
		}
	}
	return Decision{Action: Allow, Source: SourceDefault}
}

func matchesDomain(host, domain string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	domain = strings.ToLower(domain)
	return host == domain || strings.HasSuffix(host, "."+domain)
}
