package main

import (
	"regexp"
)

func Quotes(text string) string {
	re := regexp.MustCompile(`'\s*(.*?)\s*'`)
	text = re.ReplaceAllString(text, `'$1'`)

	p1 := regexp.MustCompile(`"\s*(.*?)\s*"`)

	text = p1.ReplaceAllString(text, `"$1"`)

	return text
}
