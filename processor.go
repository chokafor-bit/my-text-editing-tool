package main

func ProcessText(text string) string {
	text = StrConvert(text)
	text = Casing(text)
	text = Punctuation(text)
	text = Quotes(text)
	text = AToAn(text)
	return text
}
