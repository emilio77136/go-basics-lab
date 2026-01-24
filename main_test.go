package main

import "testing"

func TestCelsiusToFahrenheit(t *testing.T) {
	tests := []struct {
		input   float64
		want    float64
		wantErr bool
	}{
		{0, 32, false}, //0 C = 32 F(returns no error)
		{100, 212, false},

		{-273.15, -459.67, false}, //exactly absolut 0, no error

		{-274, 0, true}, //over absolute0, returns error
		{-300, 0, true},
	}

	for _, tt := range tests {
		got, err := CelsiusToFahrenheit(tt.input)
		if tt.wantErr {
			if err == nil {
				t.Errorf("CelsiusToFahrenheit(%v) expected error, got nil", tt.input)
			}
		} else {
			if err != nil {
				t.Errorf("CelsiusToPahrenheit(%v) unexpected error: %v", tt.input, err)
			} else if got != tt.want {
				t.Errorf("CelsiusToFahrenheit(%v) = %v, want %v", tt.input, got, tt.want)
			}
		}
	}
}

func TestFahrenheitToCelsius(t *testing.T) {
	tests := []struct {
		input   float64
		want    float64
		wantErr bool
	}{
		{32, 0, false}, //32 F is 0 C, no error
		{212, 100, false},

		{-459.67, -273.15, false}, //exactly absolute0, no error

		{-460, 0, true}, //over absolute 0, error
		{-500, 0, true},
	}

	for _, tt := range tests {
		got, err := FahrenheitToCelsius(tt.input)
		if tt.wantErr {
			if err == nil {
				t.Errorf("FahrenheitToCelsius(%v) expected error, got nil", tt.input)
			}
		} else {
			if err != nil {
				t.Errorf("FahrenheitToCelsius(%v) unexpected error: %v", tt.input, err)
			} else if got != tt.want {
				t.Errorf("FahrenheitToCelsius(%v) = %v, want %v", tt.input, got, tt.want)
			}
		}
	}
}

// Part 2 ......................................................................

func TestAverage(t *testing.T) {
	tests := []struct {
		name    string
		input   []float64
		want    float64
		wantErr bool
	}{
		{"normal data", []float64{2, 4, 6}, 4, false},
		{"single element", []float64{5}, 5, false},
		{"empty slice", []float64{}, 0, true},
	}

	for _, tt := range tests {
		got, err := Average(tt.input)

		if tt.wantErr {
			if err == nil {
				t.Errorf("%s: expected error, got nil", tt.name)
			}
		} else {
			if err != nil {
				t.Errorf("%s: expected error, %v", tt.name, err)
			} else if got != tt.want {
				t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
			}
		}

	}

}

func TestFindMinMax(t *testing.T) {
	tests := []struct {
		name    string
		input   []int
		wantMin int
		wantMax int
		wantErr bool
	}{
		{"normal data", []int{3, 1, 9, -2}, -2, 9, false},
		{"simple element", []int{5}, 5, 5, false},
		{"empty slice", []int{}, 0, 0, true},
	}

	for _, tt := range tests {
		min, max, err := FindMinMax(tt.input)

		if tt.wantErr {
			if err == nil {
				t.Errorf("%s: expected error, got nil", tt.name)
			}
		} else {
			if min != tt.wantMin || max != tt.wantMax {
				t.Errorf(
					"%s: got min=%v max%v, want min= %v max=%v",
					tt.name, min, max, tt.wantMin, tt.wantMax,
				)
			}

		}

	}

}

func TestFilterPositive(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{"normal data", []int{-3, 0, 4, 7, -1}, []int{4, 7}},
		{"all negative", []int{-5, -2, -1}, []int{}},
		{"single positive", []int{5}, []int{5}},
		{"empty slice", []int{}, []int{}},
	}

	for _, tt := range tests {
		got := FilterPositive(tt.input)

		if len(got) != len(tt.want) {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
			continue
		}

		for i, v := range got {
			if v != tt.want[i] {
				t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
				break
			}
		}
	}
}
