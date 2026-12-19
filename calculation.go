package wsuniversallib

import "math"

const (
	invalid           = -1
	roundingPrecision = 1e9
)

var categoryRates = map[int]float64{1: 1.15, 2: 1.4, 3: 2.05}

var supplierLossPercent = map[int]float64{1: 0.3, 2: 0.12}

type Calculation struct{}

func (Calculation) GetQuantityForOrder(categoryId, supplierId, count int, price, discount float32) int {
	rate, okCategory := categoryRates[categoryId]
	loss, okSupplier := supplierLossPercent[supplierId]
	if !okCategory || !okSupplier || count <= 0 || price <= 0 || discount < 0 || discount > 100 {
		return invalid
	}
	base := float64(count) * float64(price) * (1 - float64(discount)/100) * rate
	total := base / (1 - loss/100)
	// Rounding first keeps 5535.0000000001 from becoming 5536.
	return int(math.Ceil(math.Round(total*roundingPrecision) / roundingPrecision))
}
