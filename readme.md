# Archived
# See https://github.com/Cyphrme/OrderedMap

Previously:
## orderedmap



[![Build Status](https://travis-ci.com/iancoleman/orderedmap.svg)](https://travis-ci.com/iancoleman/orderedmap)

A golang data type equivalent to python's collections.OrderedDict

Retains order of keys in maps

Can be JSON serialized / deserialized

Forked from [Ian Coleman's orderedmap](https://github.com/iancoleman/orderedmap).

### Usage

```go
package main

import (
    "encoding/json"
    "github.com/zamicol/orderedmap"
)

func main() {

    // use New() instead of o := map[string]any{}
    o := orderedmap.New()

    // use Set instead of o["a"] = 1
    o.Set("a", 1)

    // add some value with special characters. MarshalJSON does not HTML-escape
    // <, >, or & by default, unlike encoding/json. Use SetEscapeHTML(true) to
    // turn it on. json.Marshal will still escape the result.
    o.Set("b", "\\.<>[]{}_-")

    // use Get instead of i, ok := o["a"]
    val, ok := o.Get("a")

    // use Keys instead of for k, v := range o
    keys := o.Keys()
    for _, k := range keys {
        v, _ := o.Get(k)
    }

    // use o.Delete instead of delete(o, key)
    o.Delete("a")

    // serialize to a json string using encoding/json
    bytes, err := json.Marshal(o)
    prettyBytes, err := json.MarshalIndent(o, "", "  ")

    // deserialize a json string using encoding/json
    // all maps (including nested maps) will be parsed as orderedmaps
    s := `{"a": 1}`
    err := json.Unmarshal([]byte(s), &o)

    // sort the keys
    o.SortKeys(sort.Strings)

    // sort by Pair
    o.Sort(func(a *orderedmap.Pair, b *orderedmap.Pair) bool {
        return a.Value().(float64) < b.Value().(float64)
    })
}
```

### Caveats

* OrderedMap only takes strings for the key, as per [the JSON spec](http://json.org/).
* MarshalJSON does not HTML-escape `<`, `>`, or `&` by default, unlike encoding/json. Use `SetEscapeHTML(true)` to turn that on. `encoding/json.Marshal` will still escape the result; call `MarshalJSON` directly or use a `json.Encoder` with `SetEscapeHTML(false)`.

### Tests

```
go test
```

### Alternatives

None of the alternatives offer JSON serialization.

* [cevaris/ordered_map](https://github.com/cevaris/ordered_map)
* [mantyr/iterator](https://github.com/mantyr/iterator)
