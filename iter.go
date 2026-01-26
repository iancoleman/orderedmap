//go:build go1.23

package orderedmap

import "iter"

func (o *OrderedMap) All() iter.Seq2[string, any] {
	return func(yield func(key string, value any) bool) {
		for _, key := range o.keys {
			if !yield(key, o.values[key]) {
				break
			}
		}
	}
}
