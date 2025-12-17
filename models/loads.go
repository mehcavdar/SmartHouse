package models

type ElectricLoad struct {
	Name       string
	Power      float64 // kW cinsinden güç tüketimi
	Priority   string  // Öncelik seviyesi
	WorkHours  []int   // Çalışma saatleri (örneğin: [8, 12, 18, 22])
	HourRanges []string
}

// LoadPriority belirli bir yükün öncelik seviyesini temsil eder
type LoadPriority int

const (
	HighestPriority LoadPriority = iota + 1
	HighPriority
	MeanPriority
	LowPriority
	LowestPriority
)
