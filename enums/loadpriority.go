package enums

type LoadPriority int

const (
	HighestPriority LoadPriority = iota + 1
	HighPriority
	MeanPriority
	LowPriority
	LowestPriority
)

//go:generate stringer -type=LoadPriority
