package main

func twoSum2(nums []int, target int) []int {
	m := make(map[int]int)
	for i, n := range nums {
		compliment := target - n

		if c, ok := m[compliment]; ok {
			return []int{c, i}
		}

		m[n] = i
	}

	return nil
}

func main() {
	nums := []int{2, 7, 11, 15}
	target := 9
	indexes := twoSum2(nums, target)
	println(indexes)
}
