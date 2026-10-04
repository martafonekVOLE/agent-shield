package resolver

type Action int

const (
	Allow Action = iota
	Block
)

func (a Action) String() string {
	if a == Block {
		return "block"
	}
	return "allow"
}

type Target struct {
	Host string
	Port string
	URL  string
}

type Decision struct {
	Action Action
	Reason string
	Source string
}

const blockMessagePrefix = "blocked by agent-shield: "

func (d Decision) Message() string {
	return blockMessagePrefix + d.Reason + " [" + d.Source + "]"
}
