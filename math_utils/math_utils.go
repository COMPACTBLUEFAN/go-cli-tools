package math

import "fmt"

func IsEven(n int) bool {
	return n%2 == 0
}

func Power(base, exp int) int {
	if exp == 0 {
		return 1
	}
	result := 1
	if exp > 0 {
		for i := 0; i < exp; i++ {
			result = result * base
		}
	} else {
		fmt.Println("Error: Exponent must be positive")
	}
	return result
}
func Multi(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	result := 0
	if a > 0 && b > 0 {
		for i := 1; i <= b; i++ {
			result += a
		}
	} else if b < 0 {
		for i := -1; i >= b; i-- {
			result += a
		}
	} else if a < 0 {
		for i := -1; i >= a; i-- {
			result += b
		}
	}
	if a < 0 || b < 0 {
		return -result
	}
	return result
}
