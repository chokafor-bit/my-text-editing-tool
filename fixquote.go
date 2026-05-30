package main

import (
	"regexp"
	"strings"
)

func FixQuotes(text string) string {
	p1 := regexp.MustCompile(`\s+'`)
	p2 := regexp.MustCompile(`\s'`)

	text = p1.ReplaceAllString(text, "'")
	text = p2.ReplaceAllString(text, "'")

	text = strings.ReplaceAll(text, ":", ": ")

	return text
}
