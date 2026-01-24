package main

import (
	"fmt"
	"sort"
)

const AbsoluteZeroC float64 = -273.15
const AbsoluteZeroF float64 = -459.67

func CelsiusToFahrenheit(c float64) (float64, error) {
	if c < AbsoluteZeroC {
		return 0, fmt.Errorf("temperature below absolute zero")
	}
	return (c * 9 / 5) + 32, nil
}

func FahrenheitToCelsius(f float64) (float64, error) {
	if f < AbsoluteZeroF {
		return 0, fmt.Errorf("temperature below absolute zero")
	}
	return (f - 32) * 5 / 9, nil
}

//P2

func Average(numbers []float64) (float64, error) {
	if len(numbers) == 0 {
		return 0, fmt.Errorf("cannot calculate average of empty slice")
	}

	var sum float64
	for _, n := range numbers {
		sum += n
	}

	return sum / float64(len(numbers)), nil
}

func FindMinMax(numbers []int) (min int, max int, err error) {
	if len(numbers) == 0 {
		return 0, 0, fmt.Errorf("cannot find min/max of empty slice")
	}

	min = numbers[0]
	max = numbers[0]

	for _, n := range numbers[1:] {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
	}
	return min, max, nil
}

func FilterPositive(number []int) []int {
	result := []int{}

	for _, n := range number {
		if n > 0 {
			result = append(result, n)
		}
	}
	return result
}

// bonus

func Median(nums []float64) (float64, error) {

	sorted := make([]float64, len(nums))
	copy(sorted, nums)

	sort.Float64s(sorted)

	n := len(sorted)
	mid := n / 2

	if n%2 != 0 {
		return sorted[mid], nil
	}

	return (sorted[mid-1] + sorted[mid]) / 2, nil

}

func isValidTemperature(temp float64, unit string) bool {

	switch unit {
	case "C":
		return temp >= -273.15
	case "F":
		return temp >= -459.67
	default:
		return false
	}

}

/////////////////////////////////////////////////////////////////////////////

func main() {
	// Part 1
	celsiusTemps := []float64{0, 25, 100, -10, 37.5}

	fmt.Println("Temperature Conversions: ")
	for _, c := range celsiusTemps {
		f, err := CelsiusToFahrenheit(c)
		if err != nil {
			fmt.Println("Error: ", err)
			continue
		}
		fmt.Printf("%.2f C = %.2f F\n", c, f)
	}

	fmt.Println()

	fahrenheitTemps := []float64{32, 68, 212, -40, 98.6}

	fmt.Println("Temperature Conversions: ")
	for _, f := range fahrenheitTemps {
		c, err := FahrenheitToCelsius(f)
		if err != nil {
			fmt.Println("Error: ", err)
			continue
		}
		fmt.Printf("%.2f F = %.2f C\n", f, c)
	}

	fmt.Println()
	// Part 2
	numbers := []int{-5, 3, 0, -12, 8, 15, -3, 22}

	fmt.Println(numbers)

	floatNums := []float64{}
	for _, n := range numbers {
		floatNums = append(floatNums, float64(n))
	}

	avg, err := Average(floatNums)
	if err != nil {
		fmt.Println("Average error: ", err)
	} else {
		fmt.Printf("Average: %.2f\n", avg)
	}

	min, max, err := FindMinMax(numbers)
	if err != nil {
		fmt.Println("MinMax error: ", err)
	} else {
		fmt.Printf("Min: %d, Max: %d\n", min, max)
	}

	positives := FilterPositive(numbers)
	fmt.Println("Positive numbers:", positives)

	fmt.Println()
	// Bonus
	m, _ := Median([]float64{3, 1, 4, 2})
	fmt.Println(m)

	println(isValidTemperature(25, "C"))
	println(isValidTemperature(-500, "F"))

}
