package models

import (
	"github.com/wcharczuk/go-chart/v2"
	"os"
)

/*
// Yenilenebilir enerji kaynaklarını temsil eden yapı

	type EnergySource struct {
		Type       string  // "PV" veya "Wind"
		Capacity   float64 // kW cinsinden kapasite
		Production float64 // Günlük üretilen enerji miktarı
	}

// Meteorolojik verileri temsil eden yapı

	type MeteorologicalData struct {
		SolarIrradiance float64 // Güneş radyasyonu (W/m²)
		WindSpeed       float64 // Rüzgar hızı (m/s)
	}

	type WindProduction struct {
		HourRange     string
		WindActivity  string
		ProductionKWh float64
	}

	var DailyWindProduction = []WindProduction{
		{"00-01", "Orta (20%)", 0.09},
		{"01-02", "Düşük (15%)", 0.07},
		{"02-03", "Düşük (15%)", 0.07},
		{"03-04", "Düşük (15%)", 0.07},
		{"04-05", "Orta (25%)", 0.11},
		{"05-06", "Orta (30%)", 0.14},
		{"06-07", "Yüksek (40%)", 0.18},
		{"07-08", "Yüksek (50%)", 0.23},
		{"08-09", "Yüksek (55%)", 0.25},
		{"09-10", "Yüksek (55%)", 0.25},
		{"10-11", "Yüksek (50%)", 0.23},
		{"11-12", "Yüksek (45%)", 0.20},
		{"12-13", "Orta (40%)", 0.18},
		{"13-14", "Orta (40%)", 0.18},
		{"14-15", "Yüksek (50%)", 0.23},
		{"15-16", "Yüksek (55%)", 0.25},
		{"16-17", "Yüksek (50%)", 0.23},
		{"17-18", "Orta (40%)", 0.18},
		{"18-19", "Orta (30%)", 0.14},
		{"19-20", "Orta (25%)", 0.11},
		{"20-21", "Orta (20%)", 0.09},
		{"21-22", "Düşük (15%)", 0.07},
		{"22-23", "Düşük (15%)", 0.07},
		{"23-24", "Düşük (15%)", 0.07},
	}
*/
type WindProduction struct {
	HourRange     string
	WindActivity  string
	ProductionKWh float64
}
type HourlyPVProduction struct {
	HourRange  string
	Intensity  string
	Production float64
}
type SolarSystem struct {
	Season              string
	PVPanelPower        float64
	SolarRadiation      []float64
	DailyLoadProfile    [24]float64
	ElectricLoads       []ElectricLoadd
	PVProduction        []HourlyPVProduction
	DailyWindProduction []WindProduction
}

type ElectricLoadd struct {
	Hours      [2]int // [start, end)
	RatedPower float64
}

func (s *SolarSystem) GetSolarRadiation() {
	if s.Season == "Summer" {
		s.SolarRadiation = []float64{0.09, 0.07, 0.07, 0.07,
			0.11, 0.14, 0.18, 0.23,
			0.25, 0.25, 0.23, 0.20,
			0.18, 0.18, 0.23, 0.25,
			0.23, 0.18, 0.14, 0.11,
			0.09, 0.07, 0.07, 0.07}
	} else {
		s.SolarRadiation = []float64{0.09, 0.07, 0.07, 0.07,
			0.11, 0.14, 0.18, 0.23,
			0.25, 0.25, 0.23, 0.20,
			0.18, 0.18, 0.23, 0.25,
			0.23, 0.18, 0.14, 0.11,
			0.09, 0.07, 0.07, 0.07}
	}
}

func (s *SolarSystem) CalculateDailyLoadProfile() {
	for _, load := range s.ElectricLoads {
		start := load.Hours[0]
		end := load.Hours[1]
		for hour := start; hour < end; hour++ {
			s.DailyLoadProfile[hour] += load.RatedPower
		}
	}
}

func (s *SolarSystem) CalculatePVProduction() {
	hourLabels := [24]string{
		"00-01", "01-02", "02-03", "03-04", "04-05", "05-06",
		"06-07", "07-08", "08-09", "09-10", "10-11", "11-12",
		"12-13", "13-14", "14-15", "15-16", "16-17", "17-18",
		"18-19", "19-20", "20-21", "21-22", "22-23", "23-24",
	}

	intensityLabels := [24]string{
		"Orta (20%)", "Düşük (15%)", "Düşük (15%)", "Düşük (15%)",
		"Orta (25%)", "Orta (30%)", "Yüksek (40%)", "Yüksek (50%)",
		"Yüksek (55%)", "Yüksek (55%)", "Yüksek (50%)", "Yüksek (45%)",
		"Orta (40%)", "Orta (40%)", "Yüksek (50%)", "Yüksek (55%)",
		"Yüksek (50%)", "Orta (40%)", "Orta (30%)", "Orta (25%)",
		"Orta (20%)", "Düşük (15%)", "Düşük (15%)", "Düşük (15%)",
	}

	s.PVProduction = make([]HourlyPVProduction, 24)

	for i := 0; i < 24; i++ {
		production := s.PVPanelPower * s.SolarRadiation[i] // kWh
		s.PVProduction[i] = HourlyPVProduction{
			HourRange:  hourLabels[i],
			Intensity:  intensityLabels[i],
			Production: production,
		}
	}
}
func (s *SolarSystem) DrawWindProductionChart(filename string) error {
	xTicks := []chart.Tick{}
	xValues := []float64{}
	yValues := []float64{}

	for i, entry := range s.DailyWindProduction {
		xValues = append(xValues, float64(i))
		yValues = append(yValues, entry.ProductionKWh)
		xTicks = append(xTicks, chart.Tick{
			Value: float64(i),
			Label: entry.HourRange,
		})
	}

	graph := chart.Chart{
		Width:  1280,
		Height: 600,
		XAxis: chart.XAxis{
			Name:  "Saat Aralığı",
			Ticks: xTicks,
		},
		YAxis: chart.YAxis{
			Name: "Üretim (kWh)",
		},
		Series: []chart.Series{
			chart.ContinuousSeries{
				Name:    "Rüzgar Üretimi",
				XValues: xValues,
				YValues: yValues,
			},
		},
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	return graph.Render(chart.PNG, file)
}
func (s *SolarSystem) DrawWindProductionBarChart(filename string) error {
	var bars []chart.Value

	for _, entry := range s.DailyWindProduction {
		bars = append(bars, chart.Value{
			Label: entry.HourRange,
			Value: entry.ProductionKWh,
		})
	}

	graph := chart.BarChart{
		Title:      "Rüzgar Enerjisi Üretimi",
		TitleStyle: chart.Style{
			//	Show: true,
		},
		Width:      1280,
		Height:     600,
		BarWidth:   25,
		BarSpacing: 5,
		XAxis:      chart.Style{
			//Show: true,
		},
		YAxis: chart.YAxis{
			Name:  "Üretim (kWh)",
			Style: chart.Style{
				//Show: true,
			},
		},
		Bars: bars,
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	return graph.Render(chart.PNG, file)
}
