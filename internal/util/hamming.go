package util

import "ascii-art/internal/data/model"

// hammingDistance calculates the Hamming distance between two strings.
// If the strings are of unequal lengths, the longer string is truncated.
func hammingDistance(a, b string) int {
	if len(a) > len(b) {
		a = a[:len(b)]
	} else if len(b) > len(a) {
		b = b[:len(a)]
	}
	distance := 0
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			distance++
		}
	}
	return distance
}

// MinHammingDistanceMapKeys finds the key in model.PropertyRegistry with the smallest hamming distance to the target string.
func MinHammingDistanceMapKeys(target string) string {
	minDistance := -1
	var closest string
	for key := range model.PropertyRegistry {
		d := hammingDistance(target, key)
		if minDistance == -1 || d < minDistance {
			minDistance = d
			closest = key
		}
	}
	return closest
}
