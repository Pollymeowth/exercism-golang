package cars

// CalculateWorkingCarsPerHour calculates how many working cars are
// produced by the assembly line every hour.
func CalculateWorkingCarsPerHour(productionRate int, successRate float64) float64 {
	result := float64(productionRate) * (successRate * 0.01)
    return result
}

// CalculateWorkingCarsPerMinute calculates how many working cars are
// produced by the assembly line every minute.
func CalculateWorkingCarsPerMinute(productionRate int, successRate float64) int {
	result := float64(productionRate) * (successRate * 0.01)
    carsPerMin := int(result) / 60
    return carsPerMin
}

// CalculateCost works out the cost of producing the given number of cars.
func CalculateCost(carsCount int) uint {
	partsOfTen := carsCount / 10
    remainder := carsCount % 10
    totalValue := uint(partsOfTen * 95000) + uint(remainder * 10000)
    return totalValue
}
