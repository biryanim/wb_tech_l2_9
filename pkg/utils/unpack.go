package utils

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

var ErrInvalidString = errors.New("invalid input string")

func CountSequenceOfNumbers(str string, i *int) (int, error) {
	end := 0
	for end = 0; end < len(str); end++ {
		if !unicode.IsDigit(rune(str[end])) {
			break
		}
	}
	//fmt.Println(end)
	count, err := strconv.Atoi(str[0:end])
	if err != nil {
		return 0, ErrInvalidString
	}
	*i += end - 1
	return count, nil
}

func Unpack(input string) (string, error) {
	result := strings.Builder{}
	var (
		lastChar      rune
		escaped       bool
		lastCharValid bool
	)
	for i := 0; i < len(input); i++ {
		r := rune(input[i])

		if escaped {
			result.WriteRune(r)
			lastChar = r
			lastCharValid = true
			escaped = false
			continue
		}

		if r == '\\' {
			escaped = true
			continue
		}

		if unicode.IsDigit(r) {
			if !lastCharValid {
				fmt.Println(string(r), string(lastChar), lastCharValid)
				return "", ErrInvalidString
			}

			count, err := CountSequenceOfNumbers(input[i:], &i)
			if err != nil {
				return "", err
			}

			for k := 1; k < count; k++ {
				result.WriteRune(lastChar)
			}

			lastChar = r
			lastCharValid = false
			continue
		}
		lastChar = r
		lastCharValid = true
		result.WriteRune(r)
	}

	return result.String(), nil
}
