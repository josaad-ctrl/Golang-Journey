package piscine

func Compact(ptr *[]string) int {
	if ptr == nil {
		return 0
	}

	result := []string{}

	for _, item := range *ptr {
		if item != "" {
			result = append(result, item)
		}
	}

	*ptr = result
	return len(result)
}
