package main

import "strings"

func ProcessText(text string) string {
	g := strings.Split(text, "\n")
	for i := range g {
		g[i] = StrConvert(g[i])
		g[i] = ApplyCasing(g[i])
		g[i] = Fixpunctuation(g[i])
		g[i] = FixQuotes(g[i])
		g[i] = AdjustArticle(g[i])
	}
	return strings.Join(g, "\n")
}
