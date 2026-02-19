package story

type Story struct {
	Start NodeID
	Nodes map[NodeID]*Node
}

type Node struct {
	ID       NodeID
	Title    string
	Text     string
	Choices  []Choice
	OnEnter  []Effect
}

type Choice struct {
	ID      string
	Text    string
	To      NodeID
	When    *Condition
	Effects []Effect
}

type NodeID string

type State struct {
	Flags   map[string]bool
	Vars    map[string]int
	Visited map[NodeID]int
}

type Condition struct {
	All []CondAtom
	Any []CondAtom
	Not *CondAtom
}

type CondAtom struct {
	FlagIs    *FlagIs
	VarGE     *VarGE
	VisitedGE *VisitedGE
}

type FlagIs struct {
	Key   string
	Value bool
}

type VarGE struct {
	Key   string
	Value int
}

type VisitedGE struct {
	Node  NodeID
	Count int
}

type Effect struct {
	SetFlag *SetFlag
	AddVar  *AddVar
}

type SetFlag struct {
	Key   string
	Value bool
}

type AddVar struct {
	Key   string
	Delta int
}
