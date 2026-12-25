# bitset

Sets of numbers for Foundation programs, plain and compressed.

- `Set` takes one bit for each number up to the largest. It suits flags, visited nodes and free
  slots.
- `Bitmap` is a [Roaring bitmap](https://roaringbitmap.org) of 32-bit numbers. Numbers that lie
  close together take one bit each and the others sixteen, so large sparse sets stay small.

Both add, remove and find numbers, walk them in rising order and combine with another set:
`Union`, `Intersect` and `Subtract`. On a `Set` these change it, on a `Bitmap` they return a new one.

`Encode` writes a bitmap in the portable format that the C, Java, Go and Rust libraries read, and
`Decode` reads one, run containers included. A damaged bitmap is refused with the reason.

## Use

```
dependency bitset ^0.1.0 registry foundation
```

```foundation
import bitset

fn shared(left bitset.Bitmap, right bitset.Bitmap) usize {
    const both = left.Intersect(right)
    both.Len()
}
```

`go run .` in `gen/` writes the test vectors with the Go library. The tests expect the same bytes.

## License

MIT OR Apache-2.0.
