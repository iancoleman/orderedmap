//go:build go1.23

package orderedmap

import "testing"

func TestAll(t *testing.T) {
	o := New()
	o.Set("one", 1)
	o.Set("two", 2)
	o.Set("break", 3)
	o.Set("four", 4)

	expectedKeys := []string{"one", "two", "break"}
	expectedValues := map[string]any{
		"one":   1,
		"two":   2,
		"break": 3,
	}
	i := 0
	for k, v := range o.All() {
		if k != expectedKeys[i] {
			t.Error("Expected key", expectedKeys[i], "but got", k)
		}
		if v != expectedValues[k] {
			t.Error("Expected value", expectedValues[k], "but got", v)
		}
		i++
		if k == "break" {
			break
		}
	}
	if i != len(expectedKeys) {
		t.Error("Expected number of elements", len(expectedKeys), "but got", i)
	}
}
