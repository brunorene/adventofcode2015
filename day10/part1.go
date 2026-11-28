package main

import (
	"strconv"
	"strings"

	"github.com/dlclark/regexp2/v2"
)

func part1(input string, times int) (int, error) {
	result := lookAndSay(input)

	for range times - 1 {
		result = lookAndSay(result)
	}

	return len(result), nil
}

var repeats = regexp2.MustCompile(`(.)\1*`)

func lookAndSay(number string) string {
	match, _ := repeats.FindStringMatch(number)

	builder := strings.Builder{}

	for match != nil {
		grs := match.Groups()
		builder.WriteString(strconv.FormatInt(int64(len(grs[0].String())), 10))
		builder.WriteRune(grs[0].Runes()[0])

		match, _ = repeats.FindNextMatch(match)
	}

	return builder.String()
}
