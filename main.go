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

//P2

func Average(numbers []float64) (float64, error){
	if len(numbers) == 0 {
		return 0, fmt.Errorf("cannot calculate average of empty slice")
	}

	var sum float64
	for _, n := range numbers {
		sum += n
	}

	return sum / float64(len(numbers)), nil
}


func FindMinMax(numbers []int) (min int, max int, err error){
	if len(numbers) == 0 {
		return 0, 0, fmt.Errorf("cannot find min/max of empty slice")
	}

	min = numbers[0]
	max = numbers [0]

	for _, n := range numbers [1:] {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
	}
	return min, max, nil
}

func FilterPositive(number []int) []int{
	result := []int{}

	for _, n := range number {
		if n > 0{
			result = append(result, n)
		}
	}
	return result
}
/////////////////////////////////////////////////////////////////////////////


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



	avg, err := Average([]float64{2.5, 3.5, 4.0})
	if err != nil{
		fmt.Println("Average error: ", err)
	}else{
		fmt.Println("Average: ", avg)
	}



	min, max, err := FindMinMax([]int {5, -2, 9, 1})
	if err != nil {
		fmt.Println("MinMax error: ", err)
	}else{
		fmt.Println("Min: ", min, "Max: ", max)
	}


	positives := FilterPositive([]int{-3, 0, 4, 7, -1})
	fmt.Println("Positive numbers: ", positives)

}
