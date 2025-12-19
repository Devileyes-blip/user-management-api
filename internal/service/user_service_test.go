package service

import (
	"testing"
	"time"
)

// TestCalculateAge tests the age calculation function
func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name     string
		dob      time.Time
		expected int
	}{
		{
			name:     "Birthday already occurred this year",
			dob:      time.Date(1990, time.January, 15, 0, 0, 0, 0, time.UTC),
			expected: time.Now().Year() - 1990,
		},
		{
			name:     "Birthday hasn't occurred yet this year",
			dob:      time.Date(1990, time.December, 31, 0, 0, 0, 0, time.UTC),
			expected: calculateAgeManual(1990, time.December, 31),
		},
		{
			name:     "Born today many years ago",
			dob:      time.Date(1985, time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC),
			expected: time.Now().Year() - 1985,
		},
		{
			name:     "Born yesterday (last year)",
			dob:      time.Now().AddDate(-1, 0, -1),
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateAge(tt.dob)
			if result != tt.expected {
				t.Errorf("calculateAge() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// Helper function to manually calculate expected age for testing
func calculateAgeManual(year int, month time.Month, day int) int {
	now := time.Now()
	age := now.Year() - year
	if now.Month() < month || (now.Month() == month && now.Day() < day) {
		age--
	}
	return age
}
