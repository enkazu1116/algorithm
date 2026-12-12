package main

import (
	"fmt"
	"strings"
)

func main() {
	// input
	order := "cba"
	s := "abcd"

	// runeへ変換
	orderR := []rune(order)
	sR := []rune(s)

	// output
	output := sortString(orderR, sR)
	fmt.Printf("回答: %s", output)
}

/*
	func sortString(order []rune, s []rune) string {
		m := make(map[int]string)

		// key: 順番, value: 文字列のマップを作成
		for i, c := range order {
			m[i] = string(c)
		}

		// orderのlen数分indexを持つsliceを作成し、mapのループ順番を保証
		var sl []int
		for i := 1; i <= len(order); i++ {
			sl = append(sl, i)
		}

		// sをマップを使用してソートする
		var ans strings.Builder
		for i := range sl {
			if strings.Contains(string(s), m[i]) {
				ans.WriteString(m[i])
			}
		}
		return ans.String()
	}
*/
func sortString(order []rune, s []rune) string {
	// sに含まれる文字数を数える
	count := make(map[rune]int)
	for _, c := range s {
		count[c]++
	}

	var ans strings.Builder

	// orderの順に、s の文字をappend
	for _, c := range order {
		for count[c] > 0 {
			ans.WriteRune(c)
			count[c]--
		}
	}

	// orderには含まれなかった文字をappend
	for _, c := range s {
		if count[c] > 0 {
			ans.WriteRune(c)
			count[c]--
		}
	}

	return ans.String()
}
