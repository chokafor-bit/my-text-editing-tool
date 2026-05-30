package main

import (
	"strings"
)

func AdjustArticle(text string) string {
	words := strings.Fields(text)
	vowels := "aeiouhAEIOUH"
	for i := 0; i < len(words)-1; i++ {
		word := words[i]
		if word == "a" && strings.ContainsAny(vowels, string(words[i+1][0])) {
			words[i] = "an"
		} else if word == "A" && strings.ContainsAny(vowels, string(words[i+1][0])) {
			words[i] = "An"
		} else if word == "an" && !strings.ContainsAny(vowels, string(words[i+1][0])) {
			words[i] = "a"
		}

	}
	return strings.Join(words, " ")
}
