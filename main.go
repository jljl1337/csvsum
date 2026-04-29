package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	var verbose bool
	var filename string

	for _, arg := range os.Args[1:] {
		if arg == "-v" {
			verbose = true
		} else if !strings.HasPrefix(arg, "-") && filename == "" {
			filename = arg
		}
	}

	if filename == "" {
		fmt.Fprintln(os.Stderr, "Error: missing CSV filename argument")
		fmt.Fprintln(os.Stderr, "Usage: csvsum [-v] <filename>")
		os.Exit(1)
	}

	// Open the file
	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	// Parse CSV
	csvReader := csv.NewReader(file)

	// Read header row
	headers, err := csvReader.Read()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading CSV header: %v\n", err)
		os.Exit(1)
	}

	// Find the "amount" column index (case-insensitive)
	amountCol := -1
	for i, h := range headers {
		if strings.EqualFold(strings.TrimSpace(h), "amount") {
			amountCol = i
			break
		}
	}

	if amountCol == -1 {
		fmt.Fprintln(os.Stderr, "Error: no 'amount' column found in CSV header")
		os.Exit(1)
	}

	// Sum all values in the amount column
	var total float64
	var rowNum int
	var skipped int

	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: error reading row %d: %v\n", rowNum+2, err)
			skipped++
			continue
		}

		rowNum++

		if amountCol >= len(record) {
			fmt.Fprintf(os.Stderr, "Warning: row %d has no amount column, skipping\n", rowNum+1)
			skipped++
			continue
		}

		val := strings.TrimSpace(record[amountCol])
		// Strip common currency symbols if present
		val = strings.TrimLeft(val, "$£€¥")

		amount, err := strconv.ParseFloat(val, 64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: row %d has invalid amount %q, skipping\n", rowNum+1, val)
			skipped++
			continue
		}

		if verbose {
			fmt.Printf("Row %d: amount = %.2f, total so far = %.2f\n", rowNum+1, amount, total+amount)
		}

		total += amount
	}

	fmt.Printf("\nRows processed : %d\n", rowNum-skipped)
	fmt.Printf("Rows skipped   : %d\n", skipped)
	fmt.Printf("Total amount   : %.2f\n", total)
}
