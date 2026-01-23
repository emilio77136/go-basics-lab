package main

import "fmt"

const AbsoluteZeroC float64 = -273.15
const AbsoluteZeroF float64 = -459.67

func CelsiusToFahrenheit(c float64) float64 {
	return (c * 9/5) + 32
}

func FahrenheitToCelsius(f float64) float64 {
	return(f - 32) * 5/9
}


func main() {
	
	c := -300.00
	f := 20.0

	if c < AbsoluteZeroC {
		fmt.Println("error temperature below absolute zero")
	}else{
		c2f := CelsiusToFahrenheit(c)
		fmt.Println(c, " celsius is ", c2f, " fahrenheit.")
	}
	
	if f < AbsoluteZeroF {
		fmt.Println("error temperature below absolute zero")
	}else{
		f2c := FahrenheitToCelsius(f)
		fmt.Println(f, " fahrenheit is ", f2c, " celsius.")
	}
}
