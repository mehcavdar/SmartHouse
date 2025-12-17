package models

// Batarya özelliklerini temsil eden yapı
type Battery struct {
	Capacity      float64 // kWh cinsinden toplam kapasite
	ChargeRate    float64 // Şarj hızı (kW)
	DischargeRate float64 // Deşarj hızı (kW)
	CurrentSoC    float64 // Mevcut şarj yüzdesi (%)
	AtLeastSoC    float64 // En az  şarj yüzdesi (%)
	MaxSoC        float64 // Maksimum şarj seviyesi (%)
	MinSoC        float64 // Minimum şarj seviyesi (%)
}

type EV struct {
	Capacity           float64    // in kWh
	ChargeRate         float64    // in kW
	DischargeRate      float64    // in kW
	CurrentSoC         float64    // Mevcut şarj yüzdesi (%)
	SoCLimits          [2]float64 // Min and Max SoC limits
	InitialSoC         float64    // in percentage
	SoCDecrease        float64    // Percentage decrease while away
	ChargingPeriods    []ChargingPeriod
	DischargingPeriods []DischargingPeriod
}

type ChargingPeriod struct {
	StartHour int
	EndHour   int
	Source    string // "Grid" or "Renewable"
}

type DischargingPeriod struct {
	StartHour int
	EndHour   int
}
