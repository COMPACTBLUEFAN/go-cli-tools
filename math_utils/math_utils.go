package math

func IsEven(n int) bool {
	return n%2 == 0
}

func Power(base, exp int) int {
	if exp == 0 {
		return 1
	}
	result := 1
	for i := 0; i < exp; i++ {
		result = result * base
	}
	return result
}
func Multi(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	result := 0
	for i := 1; i <= b; i++ {
		result += a
	}
	if a < 0 && b < 0 {
		return -result
	} else if a < 0 || b < 0 {
		return -result
	}
	return result
}
