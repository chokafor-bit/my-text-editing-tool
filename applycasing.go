package main

import (
	"strconv"
	"strings"
)

func ToUpper(s string) string {
	return strings.ToUpper(string(s))
}
func Tolower(s string) string {
	return strings.ToLower(string(s))
}
func Title(s string) string {
	return strings.ToUpper(string(s[0])) + (s[1:])
}
func ApplyCasing(text string) string {
	words := strings.Fields(text)
	var result []string
	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(") {
			command := strings.ToLower(strings.Trim(words[i], "(,)"))
			numWords := 1
			if strings.Contains(words[i], ",") && i+1 < len(words) {
				numberStr := strings.Trim(words[i+1], ")")
				v, err := strconv.Atoi(numberStr)
				if err == nil {
					numWords = v
					i++
				}
			}
			for j := 1; j <= numWords; j++ {
				index := len(result) - j
				if index >= 0 {
					if strings.Contains(command, "up") {
						result[index] = ToUpper(result[index])
					} else if strings.Contains(command, "low") {
						result[index] = Tolower(result[index])
					} else if strings.Contains(command, "cap") {
						result[index] = Title(result[index])
					}
				}
			}
		} else {
			result = append(result, words[i])
		}
	}
	return strings.Join(result, " ")
}
