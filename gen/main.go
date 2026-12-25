// Writes bitmaps with the Go Roaring library. Each line holds a name, the
// count of numbers, their sum and the bitmap in hexadecimal.
package main

import (
	"encoding/hex"
	"fmt"

	"github.com/RoaringBitmap/roaring"
)

func show(name string, set *roaring.Bitmap) {
	data, err := set.ToBytes()
	if err != nil {
		panic(err)
	}
	sum := uint64(0)
	set.Iterate(func(value uint32) bool { sum += uint64(value); return true })
	fmt.Println(name, set.GetCardinality(), sum, hex.EncodeToString(data))
}

func every(first, last, step uint32) *roaring.Bitmap {
	set := roaring.New()
	for value := uint64(first); value < uint64(last); value += uint64(step) {
		set.Add(uint32(value))
	}
	return set
}

func main() {
	show("empty", roaring.New())
	show("few", roaring.BitmapOf(1, 2, 3, 1000, 65535, 65536, 4294967295))
	left := every(0, 30000, 3)
	right := every(10000, 90000, 40)
	show("left", left)
	show("right", right)
	show("union", roaring.Or(left, right))
	show("intersect", roaring.And(left, right))
	show("subtract", roaring.AndNot(left, right))
	runs := roaring.New()
	runs.AddRange(100, 5000)
	runs.AddRange(65530, 65540)
	runs.AddRange(700000, 700009)
	runs.RunOptimize()
	show("runs", runs)
	many := roaring.New()
	for block := uint64(0); block < 6; block++ {
		many.AddRange(block<<16, block<<16+20)
	}
	many.RunOptimize()
	show("many", many)
}
