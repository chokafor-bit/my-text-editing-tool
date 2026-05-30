package main

import (
	"regexp"
)

func Fixpunctuation(text string) string {
	p1 := regexp.MustCompile(`\s([,.?:;!])`)
	text = p1.ReplaceAllString(text, "$1")

	p2 := regexp.MustCompile(`([,.?:;!])(\s*)(\w)`)
	text = p2.ReplaceAllString(text, "$1 $3")
	return text
}
