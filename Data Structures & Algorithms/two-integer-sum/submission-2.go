func twoSum(nums []int, target int) []int {
	seen := make(map[int]int)

	for idx, num :=range nums {
		needed := target - num
		if other_idx, ok := seen[needed]; ok {
        return []int{other_idx, idx}
    }
	seen[num] = idx
	}

	return []int{0,0}
    
}
