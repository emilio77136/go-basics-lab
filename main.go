package main

import "fmt"

const AbsoluteZeroC float64 = -273.15
const AbsoluteZeroF float64 = -459.67

func CelsiusToFahrenheit(c float64)(float64, error) {
	if c < AbsoluteZeroC {
		return 0, fmt.Errorf("temperature below absolute zero")
	}
	return (c * 9/5) + 32, nil
}

func FahrenheitToCelsius(f float64)(float64, error) {
	if f < AbsoluteZeroF {
		return 0, fmt.Errorf("temperature below absolute zero")
	}
	return(f - 32) * 5/9, nil
}


func main() {
	
	c := -300.00
	f := 20.0

	c2f, err := CelsiusToFahrenheit(c)
	if err != nil {
		fmt.Println("Error: ", err)
	}else{
		fmt.Println(c, " celsius is ", c2f, " fahrenheit.")
	}
	
	f2c, err := FahrenheitToCelsius(f)
	if err != nil {	
		fmt.Println("Error: ", err)
	}else{
		fmt.Println(f, " fahrenheit is ", f2c, " celsius.")
	}
}
