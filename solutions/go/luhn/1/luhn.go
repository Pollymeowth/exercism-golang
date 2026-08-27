package luhn

import "strings"

func Valid(id string) bool {
	// 1. Remove todos os espaços do texto
	clean := strings.ReplaceAll(id, " ", "")

	// 2. IDs com 1 ou menos dígitos são inválidos
	if len(clean) <= 1 {
		return false
	}

	sum := 0
	shouldDouble := false

	// 3. Percorre da direita para a esquerda
	for i := len(clean) - 1; i >= 0; i-- {
		r := clean[i]

		// Valida se contém apenas números
		if r < '0' || r > '9' {
			return false
		}

		digit := int(r - '0')

		// Dobra alternadamente (a partir do 2º elemento vindo da direita)
		if shouldDouble {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}

		sum += digit
		shouldDouble = !shouldDouble // Inverte a flag para o próximo dígito
	}

	// 4. Válido se a soma for divisível por 10
	return sum%10 == 0
}