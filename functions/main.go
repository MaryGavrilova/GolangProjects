package main

import (
	"slices"
	"strconv"
	"strings"
)

func ReturnInt() int {
	return 1
}

func ReturnFloat() float32 {
	return 1.1
}

func ReturnIntArray() [3]int {
	return [3]int{1, 3, 4}
}

func ReturnIntSlice() []int {
	return []int{1, 2, 3}
}

func IntSliceToString(slice []int) string {
	var builder strings.Builder
	for _, num := range slice {
		builder.WriteString(strconv.Itoa(num))
	}

	return builder.String()
}

func MergeSlices(slice1 []float32, slice2 []int32) []int {
	result := make([]int, 0, len(slice1)+len(slice2))
	for _, v := range slice1 {
		result = append(result, int(v))
	}
	for _, v := range slice2 {
		result = append(result, int(v))
	}

	return result
}

func GetMapValuesSortedByKey(input map[int]string) []string {
	keys := make([]int, 0, len(input))
	for k := range input {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	values := make([]string, len(keys))
	for i, k := range keys {
		values[i] = input[k]
	}

	return values
}
