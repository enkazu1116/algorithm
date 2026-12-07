package main

import (
	"fmt"
	"slices"
)

func main() {
	inputS := "挨拶は大事"
	tmpS := []rune(inputS)

	inputT := "こんにちは"
	tmpT := []rune(inputT)

	output := isAnagram(tmpS, tmpT)

	fmt.Printf("回答: %t\n", output)
	checkByteLoop(inputS, inputT)
}

// Anagramであるかどうか判定し、bool値を返す
func isAnagram(s, t []rune) bool {
	// sort -> same string
	slices.Sort(s)
	slices.Sort(t)

	return slices.Equal(s, t)
}

// byteに変換した場合にどのようにループされるのかを検証
func checkByteLoop(s, t string) {
	for i := range s {
		fmt.Printf("文字コード: %d\n", i)
	}

	for i := range t {
		fmt.Printf("文字コード: %d\n", i)
	}
}
