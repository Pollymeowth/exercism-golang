package lasagnamaster

// TODO: define the 'PreparationTime()' function
func PreparationTime(layers []string, avgTime int) int{
	if avgTime == 0 {
		avgTime = 2
	}
	result := len(layers) * avgTime
	return result
}
// TODO: define the 'Quantities()' function
func Quantities(layers []string) (noodles int, sauce float64){
	for i:= 0; i < len(layers); i++{
		if layers[i] == "noodles"{
			noodles += 50
		}
		if layers[i] == "sauce"{
			sauce += 0.2
		}
	}
	return	
}
// TODO: define the 'AddSecretIngredient()' function
func AddSecretIngredient(friendsList, myList []string){
	secretIngredient := friendsList[len(friendsList)-1]
	myList[len(myList)-1]= secretIngredient
}
// TODO: define the 'ScaleRecipe()' function
func ScaleRecipe(originRecipe []float64, portion int) []float64{
	newRecipe := []float64{}
	for i:=0; i <len(originRecipe); i++{
		value := originRecipe[i] * (float64(portion)/2)
		newRecipe = append(newRecipe, value)
	}
	return newRecipe
}
// Your first steps could be to read through the tasks, and create
// these functions with their correct parameter lists and return types.
// The function body only needs to contain `panic("")`.
//
// This will make the tests compile, but they will fail.
// You can then implement the function logic one by one and see
// an increasing number of tests passing as you implement more
// functionality.
