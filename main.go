package main

import (
	"fmt"
	"os"
)

//"File_Scanner/hashing" to add next time

func main() {
	path := "."

	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	files, err := ScanDirectory(path)

	if err != nil {
		fmt.Println("Error scanning directory: ", err)
		return
	}

	findings := Analyze(files)

	findings_grouped := make(map[string][]string)

	fmt.Println("\n--- Findings ---")

	for _, f := range findings {
		findings_grouped[f.Path] = append(findings_grouped[f.Path], f.Reason)
	}

	for path, reasons := range findings_grouped {
		fmt.Println("[!] " + path + ":")
		for _, r := range reasons {
			fmt.Println("  -", r)
		}
		fmt.Println()
	}

	fmt.Println("\n\nScan complete.")
}
