package birdwatcher

// TotalBirdCount return the total bird count by summing
// the individual day's counts.
func TotalBirdCount(birdsPerDay []int) int {
	sum := 0
	for i:= 0; i < len(birdsPerDay); i++{
		sum += birdsPerDay[i]
	}
	return sum
}

// BirdsInWeek returns the total bird count by summing
// only the items belonging to the given week.
func BirdsInWeek(birdsPerDay []int, week int) int {
	lastIndex := week * 7
	firstIndex := lastIndex - 7

	newSlice := birdsPerDay[firstIndex : lastIndex]
	sum := 0
	for i:=0; i < len(newSlice); i++{
		sum += newSlice[i]
	}
	return sum
}

// FixBirdCountLog returns the bird counts after correcting
// the bird counts for alternate days.
func FixBirdCountLog(birdsPerDay []int) []int {
	for i:=0; i<len(birdsPerDay); i++{
		if i % 2 == 0{
			birdsPerDay[i] += 1
		}
	}
	return birdsPerDay
}
