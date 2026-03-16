package strconv

import "errors"

func Atoi(s string) (int, error) {
	n := 0

	for _, ch := range s {
		if ch >= '0' && ch <= '9' {
			n = (n * 10) + int(ch-'0')
		} else {
			return 0, errors.New("cannot convert non-number rune to type int")
		}
	}

	return n, nil
}