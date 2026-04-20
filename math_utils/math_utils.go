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
