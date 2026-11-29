package main

import (
	"strings"

	"github.com/dlclark/regexp2/v2"
)

var pair = regexp2.MustCompile(`(.)\1`)

func valid(input string) bool {
	if strings.ContainsAny(input, "iol") {
		return false
	}

	match, _ := pair.FindStringMatch(input)

	if match == nil {
		return false
	}

	matchIdx := match.Capture.RuneIndex + 1

	match, _ = pair.FindNextMatch(match)

	if match == nil {
		return false
	}

	if match.Capture.RuneIndex == matchIdx {
		return false
	}

	for idx := 0; idx < len(input)-2; idx++ {
		if input[idx+2] == input[idx+1]+1 && input[idx+1] == input[idx]+1 {
			return true
		}
	}

	return false
}

func nextPass(input string) string {
	result := []byte(input)

	for idx := len(result) - 1; idx >= 0; idx-- {
		if result[idx] == 'z' {
			result[idx] = 'a'

			continue
		}

		result[idx] = result[idx] + 1

		return string(result)
	}

	return ""
}

func part1(input string) string {
	result := input

	for {
		result = nextPass(result)

		if result == "" {
			panic("reaching the end!")
		}

		if valid(result) {
			return result
		}
	}
}
