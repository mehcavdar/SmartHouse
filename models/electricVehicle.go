package models

import (
	"fmt"
)

type TimeRange struct {
	StartHour int // 0-23 saat formatında (sadece saat bilgisi yeterli)
	EndHour   int
}

type EVOperation struct {
	Mode               string    // "Charge", "Discharge", "Drive"
	Source             string    // "Grid", "Renewable", "HomeSupply", "Driving"
	PowerKW            float64   // Şarj/deşarj gücü
	TimeSlot           TimeRange // Başlangıç ve bitiş saatleri
	EffectiveEndHour   int       // Dinamik hesaplanan gerçek bitiş saati
	EffectiveEndMinute int       // Dinamik hesaplanan gerçek bitiş dakikası
}

type EVProfile struct {
	CapacityKWh       float64       // EV toplam batarya kapasitesi (kWh)
	CurrentSOCPercent float64       // Anlık SoC (%)
	MinSOCPercent     float64       // Minimum SoC limiti (%)
	MaxSOCPercent     float64       // Maksimum SoC limiti (%)
	ResetSOCPercent   float64       // Her gece 00:00'da resetlenen SoC (%)
	DailyUsageDrop    float64       // Sabah 8 - Akşam 6 kullanımında düşen SoC (%)
	Operations        []EVOperation // Günlük operasyonlar (şarj/deşarj)

	Home          *HomeProfile     // ⚡ Referans: EV ev yüklerine etki edecek
	RenewableData []WindProduction // ⚡ Saatlik üretim verisi

}

func (ev *EVProfile) UpdateEffectiveEndTimes() {
	for i, op := range ev.Operations {
		switch op.Mode {
		case "Charge":
			// Şarjda hedef MaxSOC
			endHour, endMinute := CalculateEffectiveEndHour(op.TimeSlot.StartHour, ev.CurrentSOCPercent, ev.MaxSOCPercent,
				op.PowerKW, ev.CapacityKWh)
			ev.Operations[i].EffectiveEndHour = endHour
			ev.Operations[i].EffectiveEndMinute = endMinute
		case "Discharge":
			// Deşarjda hedef MinSOC
			_, endMinute := CalculateEffectiveEndHour(op.TimeSlot.StartHour, ev.CurrentSOCPercent,
				ev.MinSOCPercent, -op.PowerKW, ev.CapacityKWh)
			ev.Operations[i].EffectiveEndHour = 22
			ev.Operations[i].EffectiveEndMinute = endMinute
		default:
			// Drive veya başka modlar için zaman değişmez
			ev.Operations[i].EffectiveEndHour = op.TimeSlot.EndHour
			ev.Operations[i].EffectiveEndMinute = 0
		}
	}
}

// Saatlik simülasyon
func (ev *EVProfile) SimulateDay() {
	// 00:00'da reset
	ev.CurrentSOCPercent = ev.ResetSOCPercent
	fmt.Printf("Başlangıç (00:00): SOC = %.2f%%\n", ev.CurrentSOCPercent)

	// Gün başında operasyon bitiş zamanlarını hesapla
	ev.UpdateEffectiveEndTimes()

	for hour := 0; hour < 24; hour++ {
		for _, op := range ev.Operations {
			// Eğer saat aralığında ve EffectiveEndTime'dan önceyse uygula
			if isActiveOperation(hour, op) {
				switch op.Mode {
				case "Charge":
					ev.charge(op.PowerKW, hour, op.Source)
				case "Discharge":
					ev.discharge(op.PowerKW, hour)
				case "Drive":
					if hour == op.TimeSlot.StartHour {
						ev.driveDrop()
					}
				}
			}
		}
		fmt.Printf("%02d:00 SOC = %.2f%%\n", hour, ev.CurrentSOCPercent)
	}
}

// Şarj fonksiyonu
func (ev *EVProfile) charge(powerKW float64, hour int, source string) {

	actualPower := powerKW
	if source == "Renewable" {
		production := ev.getWindProduction(hour)
		actualPower = minFloat(production, powerKW)
		fmt.Printf("⚡ Renewable üretim: %.2f kW, Şarj: %.2f kW\n", production, actualPower)
	}

	// SOC güncelle
	increase := (actualPower / ev.CapacityKWh) * 100
	ev.CurrentSOCPercent += increase
	if ev.CurrentSOCPercent > ev.MaxSOCPercent {
		ev.CurrentSOCPercent = ev.MaxSOCPercent
	}

	// Şebeke kaynağından ise Home yüküne yaz
	if ev.Home != nil && source != "Renewable" {
		key := formatHourKey(hour)
		ev.Home.HourlyTotal[key] += actualPower
	}

}
func (ev *EVProfile) getWindProduction(hour int) float64 {
	hourKey := fmt.Sprintf("%02d-%02d", hour, (hour+1)%24)
	for _, prod := range ev.RenewableData {
		if prod.HourRange == hourKey {
			return prod.ProductionKWh
		}
	}
	return 0
}

// Deşarj fonksiyonu
func (ev *EVProfile) discharge(powerKW float64, hour int) {
	prevSOC := ev.CurrentSOCPercent
	decreasePercent := (powerKW / ev.CapacityKWh) * 100
	ev.CurrentSOCPercent -= decreasePercent
	if ev.CurrentSOCPercent < ev.MinSOCPercent {
		ev.CurrentSOCPercent = ev.MinSOCPercent
	}
	if ev.Home != nil {
		hourKey := formatHourKey(hour)
		ev.Home.HourlyTotal[hourKey] -= powerKW
	}
	fmt.Printf(
		"[EV] Discharge at hour %02d: %.2f kW used, SOC %.2f%% → %.2f%% (Min: %.2f%%)",
		hour, powerKW, prevSOC, ev.CurrentSOCPercent, ev.MinSOCPercent,
	)
}

// Sürüş kaynaklı SOC düşüşü (sadece sabah 8'de)
func (ev *EVProfile) driveDrop() {
	ev.CurrentSOCPercent -= ev.DailyUsageDrop
	if ev.CurrentSOCPercent < ev.MinSOCPercent {
		ev.CurrentSOCPercent = ev.MinSOCPercent
	}
}

func inTimeRange(hour int, tr TimeRange) bool {
	if tr.StartHour <= tr.EndHour {
		return hour >= tr.StartHour && hour < tr.EndHour
	}
	// Gece yarısını geçiyorsa (örn. 22-6)
	return hour >= tr.StartHour || hour < tr.EndHour
}

// Operasyon bu saatte aktif mi?
func isActiveOperation(hour int, op EVOperation) bool {
	if !inTimeRange(hour, op.TimeSlot) {
		return false
	}
	// Effective End kontrolü
	if op.TimeSlot.StartHour <= op.TimeSlot.EndHour {
		return hour < op.EffectiveEndHour
	} else {
		// Gece yarısını geçiyorsa
		if hour >= op.TimeSlot.StartHour {
			return true
		}
		return hour < op.EffectiveEndHour
	}

}
func formatHourKey(hour int) string {
	nextHour := (hour + 1) % 24
	return fmt.Sprintf("%02d:00 - %02d:00", hour, nextHour)
}

// Effective End Hour hesaplar
// Başlangıç saati, mevcut SOC, hedef SOC (limit), şarj gücü ve kapasite verilir
func CalculateEffectiveEndHour(startHour int, startSOC float64, targetSOC float64, powerKW float64, capacityKWh float64) (endHour int, endMinute int) {
	if powerKW == 0 {
		// Şarj veya deşarj yoksa hiç ilerlemeye gerek yok
		return startHour, 0
	}

	// Hedef SOC'ye ulaşmak için gereken enerji (kWh cinsinden)
	energyNeeded := ((targetSOC - startSOC) / 100.0) * capacityKWh

	if energyNeeded <= 0 {
		// Başlangıç zaten hedefe ulaşmış veya aşmış
		return startHour, 0
	}

	// Kaç saat gerektiğini hesapla
	hoursNeeded := energyNeeded / powerKW

	// hoursNeeded'ı saat + dakika'ya böl
	fullHours := int(hoursNeeded)
	minutes := int((hoursNeeded - float64(fullHours)) * 60)

	// End hour hesapla
	endHour = (startHour + fullHours) % 24
	endMinute = minutes

	return endHour, endMinute
}

var evProfile = EVProfile{
	CapacityKWh:       52,
	CurrentSOCPercent: 35,
	MinSOCPercent:     25,
	MaxSOCPercent:     75,
	ResetSOCPercent:   35,
	DailyUsageDrop:    30, // Sabah 8'de evden çıkarken başlayan kullanım
	Operations: []EVOperation{
		{
			Mode:    "Charge",
			Source:  "Grid",
			PowerKW: 4,
			TimeSlot: TimeRange{
				StartHour: 0,
				EndHour:   6, // Ertesi sabah 6'ya kadar
			},
		},
		{
			Mode:    "Charge",
			Source:  "Renewable",
			PowerKW: 4,
			TimeSlot: TimeRange{
				StartHour: 6,
				EndHour:   8,
			},
		},
		{
			Mode:    "Discharge",
			Source:  "HomeSupply",
			PowerKW: 1,
			TimeSlot: TimeRange{
				StartHour: 18,
				EndHour:   22,
			},
		},
		{
			Mode:    "Drive",
			Source:  "Driving",
			PowerKW: 0, // Sürüşte sabit bir güç değeri yok, SoC düşüşü var
			TimeSlot: TimeRange{
				StartHour: 8,
				EndHour:   18,
			},
		},
	},
}

// Günü simüle et
//evProfile.SimulateDay()
