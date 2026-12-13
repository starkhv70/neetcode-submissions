func twoSum(nums []int, target int) []int {
	seen := make(map[int]int)

	for idx, num := range nums {
		needed := target - num

		if otherIdx, ok := seen[needed]; ok {
			return []int{otherIdx, idx}
		}

		seen[num] = idx
	}

	return []int{}
}
