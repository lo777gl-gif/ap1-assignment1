package main

import (
	"errors"
	"fmt"
)

const (
	MinYear = 1900
	MaxYear = 2100
)

func IsLeap(y int) bool {
	return (y%4 == 0 && y%100 != 0) || (y%400 == 0)
}

func DaysInMonth(y, m int) (int, error) {
	if err := validateYear(y); err != nil {
		return 0, err
	}
	switch m {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31, nil
	case 4, 6, 9, 11:
		return 30, nil
	case 2:
		if IsLeap(y) {
			return 29, nil
		}
		return 28, nil
	default:
		return 0, fmt.Errorf("invalid month: %d", m)
	}
}

func DayOfYear(y, m, d int) (int, error) {
	if err := validateDate(y, m, d); err != nil {
		return 0, err
	}

	total := d
	for month := 1; month < m; month++ {
		days, _ := DaysInMonth(y, month)
		total += days
	}
	return total, nil
}

func AddDays(y, m, d, n int) (int, int, int, error) {
	if err := validateDate(y, m, d); err != nil {
		return 0, 0, 0, err
	}
	if n < 0 {
		return 0, 0, 0, errors.New("n shouldn't be negative")
	}

	d += n

	for {
		maxDays, _ := DaysInMonth(y, m)
		if d <= maxDays {
			break
		}
		d -= maxDays
		m++
		if m > 12 {
			m = 1
			y++
			if y > MaxYear {
				return 0, 0, 0, fmt.Errorf("resulting year exceeds %d", MaxYear)
			}
		}
	}

	return y, m, d, nil
}

func Weekday(y, m, d int) (string, error) {
	if err := validateDate(y, m, d); err != nil {
		return "", err
	}

	weekdays := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	offsets := []int{0, 3, 2, 5, 0, 3, 5, 1, 4, 6, 2, 4}

	if m < 3 {
		y--
	}
	idx := (y + y/4 - y/100 + y/400 + offsets[m-1] + d) % 7
	return weekdays[idx], nil
}

func validateYear(y int) error {
	if y < MinYear || y > MaxYear {
		return fmt.Errorf("year %d out of range %d-%d", y, MinYear, MaxYear)
	}
	return nil
}

func validateDate(y, m, d int) error {
	maxDays, err := DaysInMonth(y, m)
	if err != nil {
		return err
	}
	if d < 1 || d > maxDays {
		return fmt.Errorf("invalid day %d for %d-%02d", d, y, m)
	}
	return nil
}

func main() {
	fmt.Println(DayOfYear(2026, 9, 1))
	fmt.Println(DayOfYear(2024, 12, 31))
	fmt.Println(DayOfYear(2026, 2, 29))
	fmt.Println(AddDays(2026, 12, 25, 10))
	fmt.Println(AddDays(2024, 2, 28, 1))
	fmt.Println(AddDays(2026, 1, 31, 365))
	fmt.Println(AddDays(2026, 1, 1, -1))
	fmt.Println(Weekday(2000, 1, 1))
	fmt.Println(Weekday(2026, 9, 1))
	fmt.Println(Weekday(2026, 12, 13))
	fmt.Println(Weekday(1899, 12, 31))

}
