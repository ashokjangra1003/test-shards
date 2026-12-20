package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

func run(r io.Reader, w io.Writer) error {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var input *Input
	if err := dec.Decode(&input); err != nil {
		return fmt.Errorf("read input: %w", err)
	}
	if input == nil {
		return fmt.Errorf("expected a JSON object")
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("expected a single JSON object")
	}
	result, err := Shard(*input)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	return encoder.Encode(result)
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
