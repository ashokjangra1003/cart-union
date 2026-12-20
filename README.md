# Cart Union

Merge guest and account baskets while respecting per-product quantity limits.

**Go 1.22+** · Standard library · Map reduction

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers overlapping items. To try your own data, send one JSON object to standard input.

```json
{"guest":{"tea":2},"account":{"tea":4,"cup":1},"cap":5}
```

The result is written to standard output.

```json
{"tea":5,"cup":1}
```

## How it works

The merge adds quantities, applies a common cap and discards zero quantities. A new map keeps both inputs unchanged. Capping before addition avoids overflowing large counts.

Read [the implementation](merge.go) and [the test cases](merge_test.go) together. The tests also cover an empty basket and a negative count. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Record quantities dropped by the cap for display at checkout.
