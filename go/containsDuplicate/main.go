package main

import (
	"fmt"
	"sort"
)

func main() {
	// 問題の値
	input := []int{1, 1, 1, 3, 3, 4, 3, 2, 4, 2}
	output := isDuplicate(input)

	fmt.Printf("回答: %t", output)
}

// 重複した値を持つか判定
func isDuplicate(nums []int) bool {
	// ソートして、連続した値があった段階で判定を返す
	sort.Ints(nums)
	for i := 0; i < len(nums)-1; i++ {
		if nums[i] == nums[i+1] {
			return true
		}
	}

	return false
}
