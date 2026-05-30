package main

import (
	"fmt"
	"os"
)

func main(){
	if len(os.Args) != 3 {
		fmt.Println("usage: go run . sample.txt result.txt")
		return
	}
	inputFile := os.Args[1]
	outputFile := os.Args[2]
	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("error reading file: %v\n", err)
		return
	}
	text := string(data)

	text = ProcessText(text)
	text += "\n"

	os.WriteFile(outputFile, []byte(text), 0644)

	fmt.Println("processing complete please check result.txt")
}


