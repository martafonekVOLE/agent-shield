package baseline

import (
	_ "embed"

	"gopkg.in/yaml.v3"
)

//go:embed baseline.yaml
var embeddedYAML []byte

var current = mustLoad(embeddedYAML)

type baselineDoc struct {
	Allowlist []string `yaml:"allowlist"`
	Blocklist []string `yaml:"blocklist"`
}

func mustLoad(data []byte) RuleSet {
	var doc baselineDoc
	if err := yaml.Unmarshal(data, &doc); err != nil {
		panic("baseline: invalid embedded baseline.yaml: " + err.Error())
	}
	return RuleSet{Allowlist: doc.Allowlist, Blocklist: doc.Blocklist}
}

func Current() RuleSet { return current }
