# Test Shards

Balance Go test packages across CI runners using their previous durations.

**Go 1.22+** · Standard library · Longest processing time first

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers two balanced workers. To try your own data, send one JSON object to standard input.

```json
{"runners":2,"seconds":{"api":9,"db":6,"cli":3}}
```

The result is written to standard output.

```json
[{"packages":["api"],"seconds":9},{"packages":["db","cli"],"seconds":9}]
```

## How it works

The duration map gives one positive time per package in seconds. Sort packages by decreasing runtime and assign each to the runner with the smallest accumulated load. Alphabetical names and runner indices resolve ties. Runners are assumed equally fast.

Read [the implementation](shard.go) and [the test cases](shard_test.go) together. The tests also cover no packages and no runners. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Compare the estimated finish time with naive round-robin scheduling.
