package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

func main() {
	format := flag.String("format", "text", "Output format: text, json, sarif")
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: migrateguard [--format text|json|sarif] <file.sql> ...")
		os.Exit(2)
	}
	all := []Finding{}
	for _, path := range args {
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error reading %s: %v\n", path, err)
			os.Exit(2)
		}
		all = append(all, Analyze(path, string(data))...)
	}
	switch *format {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(map[string]interface{}{"findings": all, "total": len(all)})
	case "sarif":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(ToSARIF(all))
	default:
		icons := map[string]string{"high": "🔴", "medium": "🟡", "low": "🟢"}
		for _, f := range all {
			fmt.Printf("%s %s:%d [%s] %s\n   Lock: %s\n   Fix: %s\n\n",
				icons[f.Severity], f.File, f.Line, f.RuleID, f.Message, f.LockLevel, f.Suggestion)
		}
		if len(all) == 0 {
			fmt.Println("✅ No migration risks detected.")
		} else {
			fmt.Printf("Found %d issue(s).\n", len(all))
		}
	}
	for _, f := range all {
		if f.Severity == "high" {
			os.Exit(1)
		}
	}
}
