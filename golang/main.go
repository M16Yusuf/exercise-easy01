package main

import (
	"fmt"
	"slices"
	"strings"
)

func main() {
	fmt.Println("Jika aab =>", StringShortener("aab"))
	fmt.Println("Jika aaabba =>", StringShortener("aaabba"))
	fmt.Println("Jika aabb =>", StringShortener("aabb"))
	fmt.Println("Jika aaa =>", StringShortener("aaa"))
	fmt.Println("Jika aaabccddd =>", StringShortener("aaabccddd"))

}

func StringShortener(inputs string) string {
	arrayInputs := strings.Split(inputs, "")
	for i := 0; i <= len(arrayInputs)-1; i++ {
		if arrayInputs[i] == arrayInputs[i+1] {
			arrayInputs = slices.Delete(arrayInputs, i, i+1)
		}
	}
	for i := range arrayInputs {
		if arrayInputs[i] == arrayInputs[i+1] {
			arrayInputs = slices.Delete(arrayInputs, i, i+1)
		}
	}

	gabung := strings.Join(arrayInputs, ",")
	if len(arrayInputs) != 0 {
		return gabung
	} else {
		return "empty string"
	}
}
