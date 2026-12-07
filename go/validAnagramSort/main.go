package main

import (
	"fmt"
	"slices"
)

func main() {
	inputS := "anagram"
	tmpS := []rune(inputS)

	inputT := "nagaram"
	tmpT := []rune(inputT)

	output := isAnagram(tmpS, tmpT)

	fmt.Printf("回答: %t", output)
}

// Anagramであるかどうか判定し、bool値を返す
func isAnagram(s, t []rune) bool {
	// sort -> same string
	slices.Sort(s)
	slices.Sort(t)

	return slices.Equal(s, t)
}
