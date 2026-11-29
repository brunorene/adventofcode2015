package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValid(t *testing.T) {
	assert.True(t, valid("abcdffaa"))
	assert.True(t, valid("ghjaabcc"))
	assert.False(t, valid("hijklmmn"))
	assert.False(t, valid("abbceffg"))
	assert.False(t, valid("abbcegjk"))
}

func TestNextPass(t *testing.T) {
	assert.Equal(t, "abd", nextPass("abc"))
	assert.Equal(t, "aca", nextPass("abz"))
	assert.Equal(t, "baa", nextPass("azz"))
}

func TestPart1(t *testing.T) {
	assert.Equal(t, "abcdffaa", part1("abcdefgh"))
	assert.Equal(t, "ghjaabcc", part1("ghijklmn"))
}
