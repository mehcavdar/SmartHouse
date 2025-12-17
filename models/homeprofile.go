package models

import (
	"fmt"
	"github.com/guptarohit/asciigraph"
	"github.com/xuri/excelize/v2"
	//"gonum.org/v1/plot"
	//"gonum.org/v1/plot/plotter"
	//"gonum.org/v1/plot/vg"
	"github.com/wcharczuk/go-chart/v2" // doğru import

	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

/*
	type ElectricLoad struct {
		Name      string
		Power     float64 // kW cinsinden güç tüketimi
		Priority  string  // Öncelik seviyesi
		WorkHours []int   // Çalışma saatleri (örneğin: [8, 12, 18, 22])
	}
*/
type LoadProfile struct {
	ConsumerLoads []ElectricLoad
	Consumer      float64
}
type HomeProfile struct {
	Loads         []ElectricLoad
	LoadCurve     map[string]LoadProfile // Saatlik yük profili (saat -> tüketim kW)
	HourlyTotal   map[string]float64
	ShiftedHours  map[string]bool // <<<< BURAYI EKLE
	LoadCurveType string
	ShiftLimitKW  float64 // örnek: 3.5
}

func (hp *HomeProfile) SetCurveType(curveType string) {
	hp.LoadCurveType = curveType
}

// Method to add an ElectricLoad to HomeProfile
func (hp *HomeProfile) AddLoad(load ElectricLoad) {
	hp.Loads = append(hp.Loads, load)
}
func (hp *HomeProfile) AddPriority(index int, priority string) {
	hp.Loads[index].Priority = priority
}
func (hp *HomeProfile) getHoursBetween(start, end int) []string {
	hours := []string{}
	for hour := range hp.HourlyTotal {
		h := extractHour(hour)
		if h >= start && h < end {
			hours = append(hours, hour)
		}
	}
	return hours
}

func (hp *HomeProfile) getHoursAfter(start int) []string {
	hours := []string{}
	for hour := range hp.HourlyTotal {
		h := extractHour(hour)
		if h >= start {
			hours = append(hours, hour)
		}
	}
	return hours
}

func (hp *HomeProfile) getWrappedHourRanges(startHour int) []string {
	ranges := []string{}
	for i := 0; i < 24; i++ {
		from := (startHour + i) % 24
		to := (from + 1) % 24
		rangeStr := fmt.Sprintf("%02d - %02d", from, to)
		ranges = append(ranges, rangeStr)
	}
	return ranges
}

func (hp *HomeProfile) LoadFromMeterElectricPriority(path string, sheetName string) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
	}()

	rows, err := f.GetRows(sheetName)
	if err != nil {
		log.Fatal(err)
	}

	if len(rows) < 2 {
		log.Fatal("Excel dosyası en az 2 satır olmalı: Cihaz isimleri ve öncelikler.")
	}

	// İlk satır cihaz isimleri (index 0)
	deviceNames := []string{}
	for colIdx := 1; colIdx < len(rows[0]); colIdx++ {
		deviceNames = append(deviceNames, strings.TrimSpace(rows[0][colIdx]))
	}

	// İkinci satır priority değerleri (index 1)
	devicePriorities := []string{}
	for colIdx := 1; colIdx < len(rows[1]); colIdx++ {
		devicePriorities = append(devicePriorities, strings.TrimSpace(rows[1][colIdx]))
	}

	// LoadCurve'u oluştur
	for _, device := range deviceNames {
		hp.LoadCurve[device] = LoadProfile{
			ConsumerLoads: []ElectricLoad{},
			Consumer:      0,
		}
	}

	// Üçüncü satırdan itibaren verileri oku (index 2)
	for rowIdx := 2; rowIdx < len(rows); rowIdx++ {
		if len(rows[rowIdx]) == 0 {
			continue
		}

		hourRange := ""
		if len(rows[rowIdx]) > 0 {
			hourRange = rows[rowIdx][0] // saat aralığı (A sütunu)
		}

		for colIdx := 1; colIdx <= len(deviceNames); colIdx++ {
			if colIdx >= len(rows[rowIdx]) {
				continue
			}

			valueStr := strings.TrimSpace(rows[rowIdx][colIdx])
			if valueStr == "" {
				continue
			}

			valueStr = strings.ReplaceAll(valueStr, ",", ".")
			value, err := strconv.ParseFloat(valueStr, 64)
			if err != nil {
				log.Printf("Parse error at row %d col %d: %v", rowIdx, colIdx, err)
				continue
			}

			deviceName := deviceNames[colIdx-1]
			devicePriority := ""
			if colIdx-1 < len(devicePriorities) {
				devicePriority = devicePriorities[colIdx-1]
			}

			profile := hp.LoadCurve[deviceName]

			load := ElectricLoad{
				Name:       deviceName,
				Power:      value,
				Priority:   devicePriority,
				WorkHours:  []int{rowIdx - 2}, // saat indexi (0 = 00:00-01:00)
				HourRanges: []string{hourRange},
			}

			profile.ConsumerLoads = append(profile.ConsumerLoads, load)
			profile.Consumer += value

			hp.LoadCurve[deviceName] = profile
		}
	}
}

func (hp *HomeProfile) LoadFromMeterElectric(path string, sheetName string) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
	}()

	rows, err := f.GetRows(sheetName)
	if err != nil {
		log.Fatal(err)
	}

	if len(rows) < 2 {
		log.Fatal("Excel dosyası en az 2 satır olmalı.")
	}

	// Başlık ve Priority satırlarını oku
	deviceNames := []string{}
	for colIdx := 1; colIdx < len(rows[0]); colIdx++ {
		deviceNames = append(deviceNames, strings.TrimSpace(rows[0][colIdx]))
	}

	devicePriorities := []string{}
	for colIdx := 1; colIdx < len(rows[1]); colIdx++ {
		devicePriorities = append(devicePriorities, strings.TrimSpace(rows[1][colIdx]))
	}

	// LoadCurve'u oluştur
	for _, device := range deviceNames {
		hp.LoadCurve[device] = LoadProfile{
			ConsumerLoads: []ElectricLoad{},
			Consumer:      0,
		}
	}

	// Yeni eklediğimiz: HourlyTotal map'ini initialize et
	hp.HourlyTotal = make(map[string]float64)

	// Üçüncü satırdan itibaren veri okuma
	for rowIdx := 2; rowIdx < len(rows); rowIdx++ {
		if len(rows[rowIdx]) == 0 {
			continue
		}

		hourRange := ""
		if len(rows[rowIdx]) > 0 {
			hourRange = rows[rowIdx][0] // saat aralığı
		}

		totalConsumptionForHour := 0.0

		for colIdx := 1; colIdx <= len(deviceNames); colIdx++ {
			if colIdx >= len(rows[rowIdx]) {
				continue
			}

			valueStr := strings.TrimSpace(rows[rowIdx][colIdx])
			if valueStr == "" {
				continue
			}

			valueStr = strings.ReplaceAll(valueStr, ",", ".")
			value, err := strconv.ParseFloat(valueStr, 64)
			if err != nil {
				log.Printf("Parse error at row %d col %d: %v", rowIdx, colIdx, err)
				continue
			}

			deviceName := deviceNames[colIdx-1]
			devicePriority := ""
			if colIdx-1 < len(devicePriorities) {
				devicePriority = devicePriorities[colIdx-1]
			}

			profile := hp.LoadCurve[deviceName]

			load := ElectricLoad{
				Name:       deviceName,
				Power:      value,
				Priority:   devicePriority,
				WorkHours:  []int{rowIdx - 2},
				HourRanges: []string{hourRange},
			}

			profile.ConsumerLoads = append(profile.ConsumerLoads, load)
			profile.Consumer += value

			hp.LoadCurve[deviceName] = profile

			// Saatlik toplam tüketime ekle
			totalConsumptionForHour += value
		}

		// Saatlik toplamı map'e kaydet
		if hourRange != "" {
			hp.HourlyTotal[hourRange] = totalConsumptionForHour
		}
	}
}

func (hp *HomeProfile) DrawHourlyTotalGraph(filename string) error {
	// Saatleri sırala
	hourKeys := make([]string, 0, len(hp.HourlyTotal))
	for hour := range hp.HourlyTotal {
		hourKeys = append(hourKeys, hour)
	}
	sort.Strings(hourKeys)

	xValues := []float64{}
	yValues := []float64{}
	for idx, hour := range hourKeys {
		xValues = append(xValues, float64(idx))
		yValues = append(yValues, hp.HourlyTotal[hour])
	}

	graph := chart.Chart{
		Width:  1280,
		Height: 720,
		XAxis: chart.XAxis{
			Name: "Saat Aralığı",
			ValueFormatter: func(v interface{}) string {
				i := int(v.(float64))
				if i >= 0 && i < len(hourKeys) {
					return hourKeys[i]
				}
				return ""
			},
		},
		YAxis: chart.YAxis{
			Name: "Toplam Tüketim (kW)",
		},
		Series: []chart.Series{
			chart.ContinuousSeries{
				XValues: xValues,
				YValues: yValues,
			},
		},
	}

	// Dosyaya kaydet
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	err = graph.Render(chart.PNG, f)
	if err != nil {
		return err
	}

	return nil
}

func (hp *HomeProfile) DrawHourlyTotalStepGraph(filename string) error {
	// Saatleri sırala
	hourKeys := make([]string, 0, len(hp.HourlyTotal))
	for hour := range hp.HourlyTotal {
		hourKeys = append(hourKeys, hour)
	}
	sort.Slice(hourKeys, func(i, j int) bool {
		hi, _ := strconv.Atoi(hourKeys[i])
		hj, _ := strconv.Atoi(hourKeys[j])
		return hi < hj
	})

	xValues := []float64{}
	yValues := []float64{}
	xLabels := []string{}

	idx := 0
	for _, hour := range hourKeys {
		value := hp.HourlyTotal[hour]

		// Her saat için çift değer (step efekti)
		xValues = append(xValues, float64(idx), float64(idx+1))
		yValues = append(yValues, value, value)

		// Etiket sadece başa
		xLabels = append(xLabels, hour+" - "+fmt.Sprintf("%02d", (atoi(hour)+1)%24))
		idx += 2
	}

	graph := chart.Chart{
		Width:  1280,
		Height: 720,
		XAxis: chart.XAxis{
			Name: "Saat Aralığı",
			ValueFormatter: func(v interface{}) string {
				i := int(v.(float64))
				if i >= 0 && i < len(xLabels)*2 && i%2 == 0 {
					return xLabels[i/2]
				}
				return ""
			},
		},
		YAxis: chart.YAxis{
			Name: "Toplam Tüketim (kW)",
		},
		Series: []chart.Series{
			chart.ContinuousSeries{
				XValues: xValues,
				YValues: yValues,
			},
		},
	}

	// Dosyaya kaydet
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	return graph.Render(chart.PNG, f)
}

func (hp *HomeProfile) DrawHourlyTotalGraphToConsole() {
	hourKeys := make([]string, 0, len(hp.HourlyTotal))
	for hour := range hp.HourlyTotal {
		hourKeys = append(hourKeys, hour)
	}
	sort.Slice(hourKeys, func(i, j int) bool {
		hi, _ := strconv.Atoi(hourKeys[i])
		hj, _ := strconv.Atoi(hourKeys[j])
		return hi < hj
	})

	data := []float64{}
	for _, hour := range hourKeys {
		data = append(data, hp.HourlyTotal[hour])
	}

	graph := asciigraph.Plot(data, asciigraph.Height(15), asciigraph.Caption("Saatlik Tüketim (kW)"))
	fmt.Println(graph)
}
func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func (hp *HomeProfile) DrawHourlyTotalGraph1(filename string) error {
	hourKeys := make([]string, 0, len(hp.HourlyTotal))
	for hour := range hp.HourlyTotal {
		hourKeys = append(hourKeys, hour)
	}
	sort.Strings(hourKeys)

	xValues := []float64{}
	yValues := []float64{}
	for idx, hour := range hourKeys {
		xValues = append(xValues, float64(idx))
		yValues = append(yValues, hp.HourlyTotal[hour])

		// Eğer taşındıysa terminale log basalım
		if hp.ShiftedHours != nil && hp.ShiftedHours[hour] {
			fmt.Printf("[Shifted] Saat %s (Tüketim: %.2f kW)\n", hour, hp.HourlyTotal[hour])
		}
	}

	graph := chart.Chart{
		Width:  1280,
		Height: 720,
		XAxis: chart.XAxis{
			Name: "Saat Aralığı",
			ValueFormatter: func(v interface{}) string {
				i := int(v.(float64))
				if i >= 0 && i < len(hourKeys) {
					return hourKeys[i]
				}
				return ""
			},
		},
		YAxis: chart.YAxis{
			Name: "Toplam Tüketim (kW)",
		},
		Series: []chart.Series{
			chart.ContinuousSeries{
				Name:    "Toplam Yük",
				XValues: xValues,
				YValues: yValues,
			},
		},
	}

	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	return graph.Render(chart.PNG, f)
}
func (hp *HomeProfile) DrawHourlyTotalGraphWithComparison(filename string, original map[string]float64) error {
	hourKeys := make([]string, 0, len(hp.HourlyTotal))
	for hour := range hp.HourlyTotal {
		hourKeys = append(hourKeys, hour)
	}
	sort.Strings(hourKeys)

	xValues := []float64{}
	yValuesOriginal := []float64{}
	yValuesShifted := []float64{}

	for idx, hour := range hourKeys {
		xValues = append(xValues, float64(idx))
		yValuesOriginal = append(yValuesOriginal, original[hour])
		yValuesShifted = append(yValuesShifted, hp.HourlyTotal[hour])

		diff := hp.HourlyTotal[hour] - original[hour]
		if diff != 0 {
			fmt.Printf("[Fark] Saat %s → %.2f kW → %.2f kW (Δ %.2f kW)\n", hour, original[hour], hp.HourlyTotal[hour], diff)
		}
	}

	graph := chart.Chart{
		Width:  1280,
		Height: 720,
		XAxis: chart.XAxis{
			Name: "Saat Aralığı",
			ValueFormatter: func(v interface{}) string {
				i := int(v.(float64))
				if i >= 0 && i < len(hourKeys) {
					return hourKeys[i]
				}
				return ""
			},
		},
		YAxis: chart.YAxis{
			Name: "Toplam Tüketim (kW)",
		},
		Series: []chart.Series{
			chart.ContinuousSeries{
				Name:    "Önceki Yük",
				XValues: xValues,
				YValues: yValuesOriginal,
			},
			chart.ContinuousSeries{
				Name:    "Güncel Yük (Kaydırılmış)",
				XValues: xValues,
				YValues: yValuesShifted,
			},
		},
	}

	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	return graph.Render(chart.PNG, f)
}

func (hp *HomeProfile) OptimizingLoadShifting() {
	// 18:00 - 22:00 saat aralıkları için saat key'lerini topla
	targetHours := []string{}
	for hour := range hp.HourlyTotal {
		if IsBetween18and22(hour) {
			targetHours = append(targetHours, hour)
		}
	}
	sort.Strings(targetHours)

	// 22:00 sonrası saat aralıklarını bul
	availableHours := []string{}
	for hour := range hp.HourlyTotal {
		if IsAfter22(hour) {
			availableHours = append(availableHours, hour)
		}
	}
	sort.Strings(availableHours)

	for _, hour := range targetHours {
		if hp.HourlyTotal[hour] > hp.ShiftLimitKW {
			// Şimdi o saatteki düşük öncelikli yükleri bul
			for deviceName, profile := range hp.LoadCurve {
				newLoads := []ElectricLoad{}
				for _, load := range profile.ConsumerLoads {
					if ContainsHour(load.HourRanges, hour) {
						if load.Priority == "LowestPriority" || load.Priority == "MeanPriority" {
							// Kaydırılacak cihaz bulundu
							newHour := FindNextAvailableHour(hp, availableHours, load.Power)
							if newHour != "" {
								// Saati değiştir
								load.HourRanges = []string{newHour}
								// Yeni saatin toplam tüketimine ekle
								hp.HourlyTotal[newHour] += load.Power
								// Eski saatten tüketimi çıkar
								hp.HourlyTotal[hour] -= load.Power
							}
						}
					}
					newLoads = append(newLoads, load)
				}
				profile.ConsumerLoads = newLoads
				hp.LoadCurve[deviceName] = profile
			}
		}
	}
}

func (hp *HomeProfile) OptimizeAndShiftLoads(tariff SeasonalTariff) {
	hp.ShiftedHours = make(map[string]bool) // önce boş map oluştur

	targetHours := hp.getHoursBetween(tariff.Tariffs[1].StartHour, tariff.Tariffs[1].EndHour)
	//afterHours := hp.getHoursAfter(tariff.Tariffs[1].EndHour)
	afterHours := hp.getWrappedHourRanges(tariff.Tariffs[1].EndHour)
	sort.Strings(targetHours)
	//sort.Strings(afterHours)

	for _, hour := range targetHours {
		for deviceName, profile := range hp.LoadCurve {
			newLoads := []ElectricLoad{}
			for _, load := range profile.ConsumerLoads {
				if containsHour(load.HourRanges, hour) {
					if (load.Priority == "LowestPriority" || load.Priority == "MeanPriority") &&
						hp.HourlyTotal[hour] > hp.ShiftLimitKW {

						newHour := findAvailableHour(hp, afterHours, load.Power)
						if newHour != "" {
							oldHour := load.HourRanges[0]

							load.HourRanges = []string{newHour}
							hp.HourlyTotal[newHour] += load.Power
							hp.HourlyTotal[hour] -= load.Power

							fmt.Printf("Taşındı: %s %s → %s (Yük: %.3f kW)\n", deviceName, oldHour, newHour, load.Power)

							// ✅ Burada taşınan yeni saati işaretle
							hp.ShiftedHours[newHour] = true
						}
					}
				}
				newLoads = append(newLoads, load)
			}
			profile.ConsumerLoads = newLoads
			hp.LoadCurve[deviceName] = profile
		}
	}
}

func (hp *HomeProfile) OptimizeLoadShifting(tariff SeasonalTariff) {
	var puant Tariff
	var gece Tariff

	for _, t := range tariff.Tariffs {
		if t.Zone == PeakZone {
			puant = t
		}
		if t.Zone == NightZone {
			gece = t
		}
	}

	// 1. Puant saatlerindeki key’leri topla
	targetHours := []string{}
	for hour := range hp.HourlyTotal {
		if IsWithinHourRange(hour, puant.StartHour, puant.EndHour) {
			targetHours = append(targetHours, hour)
		}
	}
	sort.Strings(targetHours)

	// 2. Gece saatlerindeki uygun saatleri topla
	availableHours := []string{}
	for hour := range hp.HourlyTotal {
		if IsWithinHourRange(hour, gece.StartHour, gece.EndHour) {
			availableHours = append(availableHours, hour)
		}
	}
	sort.Strings(availableHours)

	// 3. Düşük öncelikli yükleri kaydır
	for _, hour := range targetHours {
		if hp.HourlyTotal[hour] > hp.ShiftLimitKW { //3.5
			for deviceName, profile := range hp.LoadCurve {
				newLoads := []ElectricLoad{}
				for _, load := range profile.ConsumerLoads {
					if ContainsHour(load.HourRanges, hour) {
						if load.Priority == "LowestPriority" || load.Priority == "MeanPriority" {
							newHour := FindNextAvailableHour(hp, availableHours, load.Power)
							if newHour != "" {
								load.HourRanges = []string{newHour}
								hp.HourlyTotal[newHour] += load.Power
								hp.HourlyTotal[hour] -= load.Power
							}
						}
					}
					newLoads = append(newLoads, load)
				}
				profile.ConsumerLoads = newLoads
				hp.LoadCurve[deviceName] = profile
			}
		}
	}
}

func (hp *HomeProfile) SupplyLoadFromProductionAndReport(windProductions []WindProduction) {
	totalInitialLoad := 0.0
	totalSupplied := 0.0

	for _, wind := range windProductions {
		normalizedWindHour := normalizeHourRange(wind.HourRange)

		found := false
		for loadHour := range hp.HourlyTotal {
			normalizedLoadHour := normalizeHourRange(loadHour)

			if normalizedWindHour == normalizedLoadHour {
				loadDemand := hp.HourlyTotal[loadHour]

				totalInitialLoad += loadDemand // Başlangıç yükünü topluyoruz

				supplied := minFloat(wind.ProductionKWh, loadDemand)
				totalSupplied += supplied

				hp.HourlyTotal[loadHour] = loadDemand - supplied

				fmt.Printf("Saat %s:\n", loadHour)
				fmt.Printf(" - Başlangıç Yükü: %.2f kWh\n", loadDemand)
				fmt.Printf(" - Rüzgar Üretimi: %.2f kWh\n", wind.ProductionKWh)
				fmt.Printf(" - Karşılanan: %.2f kWh\n", supplied)
				fmt.Printf(" - Kalan Yük: %.2f kWh\n\n", loadDemand-supplied)

				found = true
				break
			}
		}

		if !found {
			fmt.Printf("Eşleşme bulunamadı: WindProduction saati %s\n", wind.HourRange)
		}
	}

	// Toplam Karşılama Yüzdesi
	if totalInitialLoad > 0 {
		coverage := (totalSupplied / totalInitialLoad) * 100
		fmt.Printf("--------------------------------------------------\n")
		fmt.Printf("Toplam Başlangıç Yükü: %.2f kWh\n", totalInitialLoad)
		fmt.Printf("Toplam Karşılanan Yük: %.2f kWh\n", totalSupplied)
		fmt.Printf("Toplam Karşılama Oranı: %.2f%%\n", coverage)
		fmt.Printf("--------------------------------------------------\n")
	} else {
		fmt.Println("Başlangıç yükü sıfır! Hesaplama yapılamadı.")
	}
}

func (hp *HomeProfile) CalculateMonthlyBillFromDaily(tariff SeasonalTariff) float64 {
	totalDailyCost := 0.0

	for hourRange, consumption := range hp.HourlyTotal {
		hour := extractHour(hourRange) // "18:00" -> 18 gibi
		applicableRate := 0.0

		// Bu saat hangi tarifeye denk geliyor, onu bul
		for _, t := range tariff.Tariffs {
			if isHourInRange(hour, t.StartHour, t.EndHour) {
				applicableRate = t.Rate
				break
			}
		}

		// O saatteki tüketimi o saatlik tarifeyle çarp
		totalDailyCost += consumption * applicableRate
	}

	monthlyCost := totalDailyCost * 30 // 30 gün üzerinden hesap
	return monthlyCost
}

func IsBetween18and22(hourRange string) bool {
	hourParts := strings.Split(hourRange, ":")
	if len(hourParts) < 1 {
		return false
	}
	hour, _ := strconv.Atoi(hourParts[0])
	return hour >= 18 && hour < 22
}

func IsAfter22(hourRange string) bool {
	hourParts := strings.Split(hourRange, ":")
	if len(hourParts) < 1 {
		return false
	}
	hour, _ := strconv.Atoi(hourParts[0])
	return hour >= 22
}

func ContainsHour(hourRanges []string, hour string) bool {
	for _, h := range hourRanges {
		if h == hour {
			return true
		}
	}
	return false
}
func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func FindNextAvailableHour(hp *HomeProfile, availableHours []string, power float64) string {
	for _, hour := range availableHours {
		if hp.HourlyTotal[hour]+power <= hp.ShiftLimitKW {
			return hour
		}
	}
	return ""
}
func HourKeyToInt(hourKey string) int {
	// "18:00" -> 18
	h, _ := strconv.Atoi(strings.Split(hourKey, ":")[0])
	return h
}

func IsWithinHourRange(hourKey string, start int, end int) bool {
	h := HourKeyToInt(hourKey)
	if start < end {
		return h >= start && h < end
	}
	// Gece aralığı: örn. 22–06
	return h >= start || h < end
}

func extractHour(hourRange string) int {
	parts := strings.Split(hourRange, ":")
	if len(parts) < 1 {
		return 0
	}
	hour, _ := strconv.Atoi(parts[0])
	return hour
}

func containsHour(hourRanges []string, hour string) bool {
	for _, h := range hourRanges {
		if h == hour {
			return true
		}
	}
	return false
}
func isHourInRange(hour, start, end int) bool {
	if start < end {
		return hour >= start && hour < end
	}
	// Gece aralığı: örneğin 22–06
	return hour >= start || hour < end
}

func findAvailableHour(hp *HomeProfile, availableHours []string, power float64) string {
	for _, h := range availableHours {
		if hp.HourlyTotal[h]+power <= hp.ShiftLimitKW {
			return h
		}
	}
	return ""
}
func normalizeHourRange(hourRange string) string {
	// "00:00 - 01:00" -> "00-01"
	hourRange = strings.ReplaceAll(hourRange, ":00", "")
	hourRange = strings.ReplaceAll(hourRange, " ", "")
	hourRange = strings.ReplaceAll(hourRange, "-", "-")
	return hourRange
}

// Grafiği çizen fonksiyon
/*func (hp *HomeProfile) DrawHourlyTotalGraph(filename string) error {
	p := plot.New()

	p.Title.Text = "Saatlik Toplam Tüketim"
	p.X.Label.Text = "Saat"
	p.Y.Label.Text = "Toplam Tüketim (kW)"

	points := make(plotter.XYs, 0, len(hp.HourlyTotal))

	// Saat aralıklarını sıraya koymak için
	hourKeys := make([]string, 0, len(hp.HourlyTotal))
	for hour := range hp.HourlyTotal {
		hourKeys = append(hourKeys, hour)
	}
	sort.Strings(hourKeys) // Saatleri alfabetik sırala (00:00-01:00 gibi)

	for idx, hour := range hourKeys {
		// Saatlerin ilk kısmını alıp sayıya çevireceğiz ("08:00-09:00" -> 8)
		hourParts := strings.Split(hour, ":")
		hourInt := 0
		if len(hourParts) >= 1 {
			hourInt, _ = strconv.Atoi(hourParts[0])
		}
		consumption := hp.HourlyTotal[hour]
		points = append(points, plotter.XY{
			X: float64(idx),
			Y: consumption,
		})
	}

	line, pointsPlot, err := plotter.NewLinePoints(points)
	if err != nil {
		return err
	}

	p.Add(line, pointsPlot)

	p.NominalX(hourKeys...) // X eksenine saat etiketlerini koy

	// Grafiği PNG olarak kaydet
	if err := p.Save(12*vg.Inch, 6*vg.Inch, filename); err != nil {
		return err
	}
	return nil
}*/
