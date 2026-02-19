package main

func twoSum1(nums []int, target int) []int {
	indexes := []int{-1, -1}
	i := 0

	for i < len(nums)-1 {
		j := i + 1

		for j < len(nums) {
			if target == nums[i]+nums[j] {
				indexes[0] = i
				indexes[1] = j
				break
			}
			j++
		}

		if indexes[0] >= 0 {
			break
		}
		i++
	}

	return indexes
}

func main() {
	nums := []int{2, 7, 11, 15}
	target := 9
	indexes := twoSum1(nums, target)
	println(indexes)
}
