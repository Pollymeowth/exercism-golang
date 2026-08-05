//Package weather provides infos about weather in a certain location.
package weather

var (
    //CurrentCondition represents the current weather condition in a certain location.
	CurrentCondition string

    //CurrentLocation represents the city.
	CurrentLocation  string
)

//Forecast returns an string value showing informations about the weather in a specific city.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
