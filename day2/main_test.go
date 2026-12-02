package main
import("testing")
func TestTotalDistance(t *testing.T) {
	testData := map[string]int{
		"roygbv": 11,
		"vbgyor": 30,
		"vvvvvv": 35,
	}

	for program, want := range testData {
		got := calc_distance(program)
		if got != want {
			t.Errorf("totalDistance(%q) = %d, want %d", program, got, want)
		}
	}

	second_test := map[string]int{
		"groovyyoyo": 55,
		"roygbvroygbvroygbv": 103,
		"vrvbvg": 33,
	}
	for program, want := range second_test {
		longest_path := longestDistance(program)
		got := calc_distance(string(longest_path))
		if got != want {
			t.Errorf("totalDistance(%q) = %d, want %d ", program, got, want)
		}
	}
}
