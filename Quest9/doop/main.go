package main

import (
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) != 3 {
		return
	}

	val1, ok1 := AtoI(args[0])
	val2, ok2 := AtoI(args[2])
	operator := args[1]

	if !ok1 || !ok2 {
		return
	}

	var res int64

	switch operator {
	case "+":
		res = val1 + val2
		if (val2 > 0 && val1 > 9223372036854775807-val2) || (val2 < 0 && val1 < -9223372036854775808-val2) {
			return
		}
	case "-":
		res = val1 - val2
		if (val2 < 0 && val1 > 9223372036854775807+val2) || (val2 > 0 && val1 < -9223372036854775808+val2) {
			return
		}
	case "*":
		res = val1 * val2
		if val1 != 0 && res/val1 != val2 {
			return
		}
	case "/":
		if val2 == 0 {
			os.Stdout.WriteString("No division by 0\n")
			return
		}
		res = val1 / val2
	case "%":
		if val2 == 0 {
			os.Stdout.WriteString("No modulo by 0\n")
			return
		}
		res = val1 % val2
	default:
		return
	}

	PrintNbr(res)
	os.Stdout.WriteString("\n")
}

func AtoI(s string) (int64, bool) {
	var res int64
	sign := int64(1)
	i := 0
	if len(s) == 0 {
		return 0, false
	}
	if s[0] == '-' {
		sign = -1
		i = 1
	} else if s[0] == '+' {
		i = 1
	}
	if i == len(s) {
		return 0, false
	}
	for ; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		digit := int64(s[i] - '0')
		// Check for overflow during construction
		if sign == 1 && (res > (9223372036854775807-digit)/10) {
			return 0, false
		}
		if sign == -1 && (-res < (-9223372036854775808+digit)/10) {
			return 0, false
		}
		res = res*10 + digit
	}
	return res * sign, true
}

func PrintNbr(n int64) {
	if n == 0 {
		os.Stdout.WriteString("0")
		return
	}
	if n == -9223372036854775808 {
		os.Stdout.WriteString("-9223372036854775808")
		return
	}
	if n < 0 {
		os.Stdout.WriteString("-")
		n = -n
	}
	var s []byte
	for n > 0 {
		s = append([]byte{byte(n%10 + '0')}, s...)
		n /= 10
	}
	os.Stdout.Write(s)
}
