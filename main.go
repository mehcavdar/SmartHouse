package main

import (
	enums "SmartHouse/enums"
	"SmartHouse/models"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// LoadPriority belirli bir yükün öncelik seviyesini temsil eder

// Elektrik yüklerini temsil eden yapı
type ElectricLoad struct {
	Name      string
	Power     float64            // kW cinsinden güç tüketimi
	Priority  enums.LoadPriority // Öncelik seviyesi
	WorkHours []int              // Çalışma saatleri (örneğin: [8, 12, 18, 22])
}

// Ev yük profili
/*
type HomeProfile struct {
	Loads          []ElectricLoad
	DailyLoadCurve map[int]float64 // Saatlik yük profili (saat -> tüketim kW)
	dailyLoadCurve map[int]float64
}*/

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

// Batarya özelliklerini temsil eden yapı
type Battery struct {
	Capacity      float64 // kWh cinsinden toplam kapasite
	ChargeRate    float64 // Şarj hızı (kW)
	DischargeRate float64 // Deşarj hızı (kW)
	CurrentSoC    float64 // Mevcut şarj yüzdesi (%)
	AtLeastSoC    float64
	MaxSoC        float64 // Maksimum şarj seviyesi (%)
	MinSoC        float64 // Minimum şarj seviyesi (%)
}

// Yük kaydırma işlemleri için yapı
type LoadShifting struct {
	ThresholdPower float64 // Maksimum izin verilen güç (kW)
	ShiftedLoads   []ElectricLoad
}

// Enerji fiyatlandırma için yapı
type EnergyPricing struct {
	BaseRate    float64 // Normal zaman tarifesi
	PeakRate    float64 // Yoğun zaman tarifesi
	OffPeakRate float64 // Boş zaman tarifesi
}

func generateFileName() string {
	now := time.Now()
	fileName := fmt.Sprintf(
		"/Users/mehmetcavdar/GolandProjects/SmartHouse/LoadData/hourly_total_%02d%02d%02d.png",
		now.Hour(), now.Minute(), now.Second(),
	)
	return fileName
}
func main() {

	hp := models.HomeProfile{
		LoadCurve: make(map[string]models.LoadProfile),
		//ShiftLimitKW: 3.5, // kritik sınır değeri
	}

	// EV aracı oluştururken Home referansı ver
	ev := models.EVProfile{
		CapacityKWh:       52,
		CurrentSOCPercent: 35,
		MinSOCPercent:     25,
		MaxSOCPercent:     75,
		ResetSOCPercent:   35,
		DailyUsageDrop:    30,
		Home:              &hp, // 🔗 bağladık
		Operations: []models.EVOperation{
			{"Charge", "Grid", 4, models.TimeRange{0, 6}, 0, 0},
			{"Charge", "Renewable", 4, models.TimeRange{6, 8}, 0, 0},
			{"Discharge", "HomeSupply", 1, models.TimeRange{18, 22}, 0, 0},
			{"Drive", "Driving", 0, models.TimeRange{8, 18}, 0, 0},
		},
		RenewableData: []models.WindProduction{
			{"06-07", "Yüksek", 0.18},
			{"07-08", "Yüksek", 0.23},
		},
	}
	systemSummer := models.SolarSystem{
		Season:       "Summer",
		PVPanelPower: 1.0, // 1 kW örneği
		ElectricLoads: []models.ElectricLoadd{
			{Hours: [2]int{8, 12}, RatedPower: 1.5},
			{Hours: [2]int{14, 18}, RatedPower: 2.0},
		},
	}

	systemSummer.GetSolarRadiation()
	systemSummer.CalculateDailyLoadProfile()
	systemSummer.CalculatePVProduction()
	fileName := generateFileName()
	var DailyWindProduction []models.WindProduction
	for _, entry := range systemSummer.PVProduction {
		systemSummer.DailyWindProduction = append(systemSummer.DailyWindProduction, models.WindProduction{
			HourRange:     entry.HourRange,
			WindActivity:  entry.Intensity,
			ProductionKWh: entry.Production,
		})
		DailyWindProduction = append(DailyWindProduction, models.WindProduction{
			HourRange:     entry.HourRange,
			WindActivity:  entry.Intensity,
			ProductionKWh: entry.Production,
		})
	}
	fmt.Println("Oluşturulan dosya ismi:", fileName)

	_ = systemSummer.DrawWindProductionBarChart("/Users/mehmetcavdar/GolandProjects/SmartHouse/LoadData/Pv_panel_production.png")
	time.Sleep(2 * time.Second) // 2 saniye bekleme

	reader := bufio.NewReader(os.Stdin)

	for {

		fmt.Println("1. Yaz")
		fmt.Println("2. Kış")
		fmt.Println("3. Çıkış")
		fmt.Print("Bir tarife seçiniz (1 veya 3): ")
		tarifeInput, _ := reader.ReadString('\n')
		tarifeInput = strings.TrimSpace(tarifeInput)

		if tarifeInput == "3" {
			fmt.Println("Programdan çıkılıyor...")
			break
		}

		fmt.Print("Yük öteleme için bir eşik değeri giriniz (kW): ")
		esikInput, _ := reader.ReadString('\n')
		esikInput = strings.TrimSpace(esikInput)

		esik, err := strconv.ParseFloat(esikInput, 64)

		hp.ShiftLimitKW = esik
		if err != nil {
			fmt.Println("Hatalı eşik değeri girdiniz:", err)
			return
		}

		if tarifeInput == "1" {
			fmt.Println("➤ Yaz tarifesi seçildi.")
			fmt.Printf("➤ %.2f kW eşik değerine göre yük öteleme başlatılıyor...\n", esik)

			seasonalTariff := models.GetSeasonalTariff(models.Summer)

			// Excel'den yük profili oku
			hp.LoadFromMeterElectric("/Users/mehmetcavdar/GolandProjects/SmartHouse/LoadData/yuk.xlsx", "yaz")

			_ = hp.DrawHourlyTotalGraph("/Users/mehmetcavdar/GolandProjects/SmartHouse/LoadData/loadProfile.png")
			time.Sleep(2 * time.Second) // 2 saniye bekleme
			// 1. Yaz tarifesini al

			bill := hp.CalculateMonthlyBillFromDaily(seasonalTariff)
			fmt.Printf("Tahmini Yazlık Aylık Fatura: %.2f TL\n", bill)

			original := make(map[string]float64)
			for k, v := range hp.HourlyTotal {
				original[k] = v
			}
			hp.OptimizeAndShiftLoads(seasonalTariff)

			// karşılaştırmalı grafik çizilir
			hp.DrawHourlyTotalGraphWithComparison(
				"/Users/mehmetcavdar/GolandProjects/SmartHouse/LoadData/loadProfileComparisonShifted.png", original)
			time.Sleep(2 * time.Second)
			ev.SimulateDay()

			// Sonuç olarak evin HourlyTotal'ı güncellenmiş olacak
			fmt.Println("\n🔋 EV etkisi sonrası evin saatlik yükleri:")
			for hour, val := range hp.HourlyTotal {
				fmt.Printf("%s → %.2f kW\n", hour, val)
			}

			bill = hp.CalculateMonthlyBillFromDaily(seasonalTariff)
			fmt.Printf("Tahmini Yazlık Aylık Fatura: %.2f TL\n", bill)
			_ = hp.DrawHourlyTotalGraph("/Users/mehmetcavdar/GolandProjects/SmartHouse/LoadData" +
				"/loadProfileEvSimulation.png")

			originalProduction := make(map[string]float64)
			for k, v := range hp.HourlyTotal {
				original[k] = v
			}
			hp.SupplyLoadFromProductionAndReport(DailyWindProduction)

			hp.DrawHourlyTotalGraphWithComparison(
				"/Users/mehmetcavdar/GolandProjects/SmartHouse/LoadData"+
					"/loadProfileEvSimulationFromRenewable.png", originalProduction)
			time.Sleep(2 * time.Second) // 2 saniye bekleme
			bill = hp.CalculateMonthlyBillFromDaily(seasonalTariff)
			fmt.Printf("Tahmini Yazlık Aylık Fatura: %.2f TL\n", bill)

		} else if tarifeInput == "2" {
			fmt.Println("➤ Kış tarifesi seçildi.")
			fmt.Printf("➤ %.2f kW eşik değerine göre analiz yapılacak...\n", esik)

			seasonalTariff := models.GetSeasonalTariff(models.Winter)

			// Excel'den yük profili oku
			hp.LoadFromMeterElectric("/Users/mehmetcavdar/GolandProjects/SmartHouse/LoadData/yuk.xlsx", "kıs")

			_ = hp.DrawHourlyTotalGraph("/Users/mehmetcavdar/GolandProjects/SmartHouse/LoadData/loadProfile.png")
			time.Sleep(2 * time.Second) // 2 saniye bekleme
			// 1. Yaz tarifesini al

			bill := hp.CalculateMonthlyBillFromDaily(seasonalTariff)
			fmt.Printf("Tahmini Kışlık Aylık Fatura: %.2f TL\n", bill)

			original := make(map[string]float64)
			for k, v := range hp.HourlyTotal {
				original[k] = v
			}
			hp.OptimizeAndShiftLoads(seasonalTariff)

			// karşılaştırmalı grafik çizilir
			hp.DrawHourlyTotalGraphWithComparison("/Users/mehmetcavdar/GolandProjects/SmartHouse/LoadData/loadProfileComparisonShifted.png", original)
			time.Sleep(2 * time.Second) // 2 saniye bekleme
			ev.SimulateDay()

			// Sonuç olarak evin HourlyTotal'ı güncellenmiş olacak
			fmt.Println("\n🔋 EV etkisi sonrası evin saatlik yükleri:")
			for hour, val := range hp.HourlyTotal {
				fmt.Printf("%s → %.2f kW\n", hour, val)
			}

			bill = hp.CalculateMonthlyBillFromDaily(seasonalTariff)
			fmt.Printf("Tahmini Kışlık Aylık Fatura: %.2f TL\n", bill)
			_ = hp.DrawHourlyTotalGraph("/Users/mehmetcavdar/GolandProjects/SmartHouse/LoadData/loadProfileEvSimulation.png")
			time.Sleep(2 * time.Second) // 2 saniye bekleme

			originalProduction := make(map[string]float64)
			for k, v := range hp.HourlyTotal {
				original[k] = v
			}
			hp.SupplyLoadFromProductionAndReport(DailyWindProduction)

			hp.DrawHourlyTotalGraphWithComparison("/Users/mehmetcavdar/GolandProjects/SmartHouse/LoadData/loadProfileEvSimulationFromRenewable.png", originalProduction)
			time.Sleep(2 * time.Second) // 2 saniye bekleme
			bill = hp.CalculateMonthlyBillFromDaily(seasonalTariff)
			fmt.Printf("Tahmini Kışlık Aylık Fatura: %.2f TL\n", bill)
		} else if tarifeInput == "3" {
			fmt.Println("Programdan çıkılıyor...")
			break
		} else {
			fmt.Println("Geçersiz seçim yaptınız.")
		}

	}
}
