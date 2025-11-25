package temperature

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCelsiusToFahrenheit(t *testing.T) {
	tests := []struct {
		name     string
		celsius  float64
		expected float64
	}{
		{"Zero Celsius", 0, 32},
		{"Positive Temperature", 25, 77},
		{"Negative Temperature", -10, 14},
		{"Boiling Point", 100, 212},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CelsiusToFahrenheit(tt.celsius)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCelsiusToKelvin(t *testing.T) {
	tests := []struct {
		name     string
		celsius  float64
		expected float64
	}{
		{"Zero Celsius", 0, 273},
		{"Positive Temperature", 25, 298},
		{"Negative Temperature", -10, 263},
		{"Boiling Point", 100, 373},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CelsiusToKelvin(tt.celsius)
			assert.Equal(t, tt.expected, result)
		})
	}
}

