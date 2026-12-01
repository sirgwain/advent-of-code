package advent

// Duplicate2DSlice creates a deep copy of a 2D slice.
func Duplicate2DSlice[T any](original [][]T) [][]T {
	if original == nil {
		return nil
	}

	// Create a new 2D slice with the same dimensions as the original
	duplicate := make([][]T, len(original))
	for i := range original {
		duplicate[i] = make([]T, len(original[i]))
		copy(duplicate[i], original[i])
	}
	return duplicate
}
