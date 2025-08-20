package main

/*
* Description: https://leetcode.com/problems/running-sum-of-1d-array/description/
* Create a deep copy of the input slices (https://gobyexample.com/slices)
 */

func runningSum(nums []int) []int {
	results := make([]int, len(nums))
	copy(results, nums)
	for i := 1; i < len(results); i++ {
		results[i] += results[i-1]
	}
	return results
}
