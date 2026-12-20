package main

import (
	"fmt"
	"math"
	"sort"
)

type Runner struct {
	Packages []string `json:"packages"`
	Seconds  int64    `json:"seconds"`
}

type Input struct {
	Runners int              `json:"runners"`
	Seconds map[string]int64 `json:"seconds"`
}

// Shard balances Go test packages across CI runners using their previous durations.
func Shard(in Input) ([]Runner, error) {
	var zero []Runner
	if in.Runners < 1 || in.Runners > 256 {
		return zero, fmt.Errorf("runner count must be 1..256")
	}
	keys := []string{}
	for k, n := range in.Seconds {
		if k == "" || n < 1 {
			return zero, fmt.Errorf("invalid package time")
		}
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if in.Seconds[a] == in.Seconds[b] {
			return a < b
		}
		return in.Seconds[a] > in.Seconds[b]
	})
	out := make([]Runner, in.Runners)
	for i := range out {
		out[i].Packages = []string{}
	}
	for _, p := range keys {
		best := 0
		for i, r := range out {
			if r.Seconds < out[best].Seconds {
				best = i
			}
		}
		if in.Seconds[p] > math.MaxInt64-out[best].Seconds {
			return zero, fmt.Errorf("duration overflow")
		}
		out[best].Packages = append(out[best].Packages, p)
		out[best].Seconds += in.Seconds[p]
	}
	return out, nil
}
