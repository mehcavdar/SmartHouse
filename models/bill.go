package models

// Saatlik tüketim (24 elemanlı slice), her saat için kWh
type DailyConsumption [24]float64

// Günlük tüketimi alır, yaz/kış tarifesine göre aylık toplam ücreti TL cinsinden döner
/*func CalculateMonthlyBill(consumption DailyConsumption, season Season) float64 {
	tariff := .GetTariffTable(season)
	total := 0.0

	for hour, usage := range consumption {
		var zone TimeZone
		switch {
		case hour >= 6 && hour < 17:
			zone = DayZone
		case hour >= 17 && hour < 22:
			zone = PeakZone
		default:
			zone = NightZone
		}
		rate := tariff.Tariffs[zone].Rate
		total += usage * rate
	}

	return total * 30 // Aylık fatura (30 gün varsayımıyla)
}*/
