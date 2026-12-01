package main

import (
	"encoding/json"
	"os"
)

func main() {
	var r map[string]json.RawMessage
	b, _ := os.ReadFile(os.Args[1])
	if err := json.Unmarshal(b, &r); err != nil {
		panic(err)
	}
	var p any
	if err := json.Unmarshal(r["proposal"], &p); err != nil {
		panic(err)
	}
	out, _ := json.MarshalIndent(p, "", "  ")
	if err := os.WriteFile(os.Args[2], append(out, '\n'), 0o644); err != nil {
		panic(err)
	}
}
