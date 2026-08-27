//nome do pacote
package leap

// Funcao para verificar se um ano é bissexto ou não
func IsLeapYear(year int) bool {
	return (year % 4 == 0 && year % 100 != 0) || (year % 400 == 0)
}
