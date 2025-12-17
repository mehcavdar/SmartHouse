package models

type TimeZone string

const (
	DayZone   TimeZone = "Gündüz" // 06:00–17:00
	PeakZone  TimeZone = "Puant"  // 17:00–22:00
	NightZone TimeZone = "Gece"   // 22:00–06:00
)

// Zaman dilimi saat bilgileriyle birlikte
type TimeZoneDef struct {
	Name      TimeZone
	StartHour int // 0–23
	EndHour   int // 0–23
}

type Season string

const (
	Summer Season = "Yaz"
	Winter Season = "Kış"
)

type Tariff struct {
	Zone      TimeZone
	Rate      float64 // TL/kWh
	StartHour int
	EndHour   int
}

// Mevsime özgü tarife seti
type SeasonalTariff struct {
	Season  Season
	Tariffs []Tariff
}

func GetSeasonalTariff(season Season) SeasonalTariff {
	if season == Summer {
		return SeasonalTariff{
			Season: Summer,
			Tariffs: []Tariff{
				{Zone: DayZone, Rate: 1.45, StartHour: 6, EndHour: 17},
				{Zone: PeakZone, Rate: 2.35, StartHour: 17, EndHour: 22},
				{Zone: NightZone, Rate: 0.95, StartHour: 22, EndHour: 6}, // gece
			},
		}
	} else {
		return SeasonalTariff{
			Season: Winter,
			Tariffs: []Tariff{
				{Zone: DayZone, Rate: 1.55, StartHour: 7, EndHour: 18},
				{Zone: PeakZone, Rate: 2.50, StartHour: 18, EndHour: 23},
				{Zone: NightZone, Rate: 0.90, StartHour: 23, EndHour: 7},
			},
		}
	}
}
