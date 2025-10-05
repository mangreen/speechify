package main

import (
	"fmt"
	"speechify-dsa-functional-golang/src/ssml"
)

func main() {
	str := "  <speak></speak> "
	n, err := ssml.ParseSSML(str)
	if err != nil {
		fmt.Println("[ERROR]:", err)
	}

	fmt.Println("Extracted text:", ssml.SSMLNodeToText(n))
}
