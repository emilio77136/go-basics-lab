package main

import "testing"

func TestCelsiusToFahrenheit(t *testing.T){
	tests := [] struct {
		input float64
		want float64
		wantErr bool
	}{
		{0, 32, false}, //0 C = 32 F(returns no error)
		{100, 212, false},

		{-273.15, -459.67, false}, //exactly absolut 0, no error
	
		{-274, 0, true}, //over absolute0, returns error
		{-300, 0, true}, 
	}

for _, tt  := range tests {
	got, err := CelsiusToFahrenheit(tt.input)
	if tt.wantErr{
		if err == nil {
			t.Errorf("CelsiusToFahrenheit(%v) expected error, got nil", tt.input) 
		}
	}else{
		if err != nil {
			t.Errorf("CelsiusToPahrenheit(%v) unexpected error: %v", tt.input, err)
		}else if got != tt.want{
			t.Errorf("CelsiusToFahrenheit(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}	
	}
}

func TestFahrenheitToCelsius(t *testing.T){
	tests :=  [] struct {
		input float64
		want float64
		wantErr bool
	}{
		{32, 0, false}, //32 F is 0 C, no error
		{212, 100, false},
	
		{-459.67, -273.15, false}, //exactly absolute0, no error
	
		{-460, 0, true},  //over absolute 0, error
		{-500, 0, true},
	}

	for _, tt := range tets {
		got, err := FahrenheitToCelsius(tt.input)
		if tt.wantErr{
			if err == nil {
				t.Errorf("FahrenheitToCelsius(%v) expected error, got nil" tt.input)
			}
		}else{
			if err != nil{
				t.Errorf("FahrenheitToCelsius(%v) unexpected error: %v", tt.input, err)
			}else if got != tt.want{
				t.Errorf("FahrenheitToCelsius(%v) = %v, want %v", tt.input, got. tt.want)
			}
		}
	}
}
































\





