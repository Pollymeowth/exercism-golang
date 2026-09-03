package isbnverifier

import (
	"strconv"
	"strings"
)

func IsValidISBN(isbn string) bool {
	clearIsbn := strings.ReplaceAll(isbn, "-", "")

	if len(clearIsbn) != 10 {
		return false
	}

	numbers := clearIsbn[0:9]     
	digit := string(clearIsbn[9]) 

	var digitToInt int
	if digit == "X" || digit == "x" {
		digitToInt = 10
	} else {
		var err error
		digitToInt, err = strconv.Atoi(digit)
		if err != nil {
			return false 
		}
	}

	sum := 0
	for i, char := range numbers {
		num, err := strconv.Atoi(string(char))
		if err != nil {
			return false 
		}
		sum += num * (10 - i) 
	}

	totalSum := sum + digitToInt

	return totalSum%11 == 0
}
