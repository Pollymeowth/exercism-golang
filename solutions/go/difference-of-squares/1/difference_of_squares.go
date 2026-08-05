package differenceofsquares

func SquareOfSum(n int) int {
    totalSum := 0
    for i := 1; i <= n; i++ {
        totalSum += i
    }
    return totalSum * totalSum
}

func SumOfSquares(n int) int {
	totalSum := 0
    for i := 1; i <= n; i++{
        totalSum = totalSum + (i*i)
    }     
    return totalSum
}

func Difference(n int) int {
	total := SquareOfSum(n) - SumOfSquares(n)
    return total
}
