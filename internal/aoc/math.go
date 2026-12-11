package aoc

func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func GCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return Abs(a)
}

func LCM(a, b int) int { return a / GCD(a, b) * b }
