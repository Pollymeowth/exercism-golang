package collatzconjecture

import (
	"errors"
)

func CollatzConjecture(n int) (int, error) {
    if n <= 0{
        return 0, errors.New("o número deve ser um inteiro positivo")
    }
	var steps int;
	for n > 1{
       if n % 2 == 0 {
        	n = n/2
    	}else{
    		n = (n*3) + 1
        }
        steps+=1
    }
    return steps, nil
}
