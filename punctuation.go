package main

import "strings"

func Punctuation(text string) string {
	text = strings.ReplaceAll(text, " ... ", "... ")
	text = strings.ReplaceAll(text, " .", ". ")
	text = strings.ReplaceAll(text, " ,", ", ")
	text = strings.ReplaceAll(text, " !", "!")
	text = strings.ReplaceAll(text, " !", "! ")
	text = strings.ReplaceAll(text, " ?", "?")
	text = strings.ReplaceAll(text, " :", ": ")
	text = strings.ReplaceAll(text, " ;", ";")
	text = strings.ReplaceAll(text, "' ", "'")
	text = strings.ReplaceAll(text, "  '", "'")

	return text
}
