package analytics

type Sale struct {
	Product          string
	Category         string
	Quantity         int
	UnitPriceKopecks int64
	Cancelled        bool
}

type Report struct {
	RevenueKopecks    int64
	UnitsSold         int
	RevenueByCategory map[string]int64
	TopProduct        string
	InvalidSales      int
}

func AnalyzeSales(sales []Sale) Report {
	report := Report{RevenueByCategory: make(map[string]int64)}

	productQuantities := make(map[string]int)

	for _, sale := range sales {
		// Если товар отменен, то пропускаем
		if sale.Cancelled {
			continue
		}

		// Пропускаем некорректные записи
		if sale.Product == "" || sale.Category == "" || sale.Quantity <= 0 || sale.UnitPriceKopecks <= 0 {
			report.InvalidSales++
			continue
		}

		report.UnitsSold += sale.Quantity

		saleRevenue := int64(sale.Quantity) * sale.UnitPriceKopecks
		report.RevenueKopecks += saleRevenue
		report.RevenueByCategory[sale.Category] += saleRevenue

		productQuantities[sale.Product] += sale.Quantity
	}

	// Cамый продаваемый товар
	bestQty := 0
	bestProduct := ""
	for product, qty := range productQuantities {
		if qty > bestQty || (qty == bestQty && product < bestProduct) {
			bestQty = qty
			bestProduct = product
		}
	}
	report.TopProduct = bestProduct

	return report
}
