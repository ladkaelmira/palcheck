package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("palcheck", flag.ContinueOnError)
	fs.SetOutput(stderr)
	csvPath := fs.String("csv", "", "write results to a CSV file")
	quiet := fs.Bool("quiet", false, "print only palindromes")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: palcheck [flags] candidate...")
		fmt.Fprintln(stderr, "checks candidates after ignoring case and punctuation")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	candidates := fs.Args()
	if len(candidates) == 0 {
		fs.Usage()
		return 2
	}
	results := make([]Result, 0, len(candidates))
	for _, candidate := range candidates {
		results = append(results, Analyze(candidate))
	}
	if *csvPath != "" {
		if err := writeCSV(*csvPath, results); err != nil {
			fmt.Fprintln(stderr, "csv:", err)
			return 1
		}
	}
	for _, result := range results {
		if *quiet && !result.IsPalindrome {
			continue
		}
		verdict := "no"
		if result.IsPalindrome {
			verdict = "yes"
		}
		fmt.Fprintln(stdout, result.Input, result.Normalized, verdict)
	}
	return 0
}

func writeCSV(path string, results []Result) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	if err := w.Write([]string{"input", "normalized", "palindrome"}); err != nil {
		return err
	}
	for _, result := range results {
		verdict := "false"
		if result.IsPalindrome {
			verdict = "true"
		}
		if err := w.Write([]string{result.Input, result.Normalized, verdict}); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}
