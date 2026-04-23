package main

import (
	"strings"
	"time"
)

func Analyze(files []FileInfo) []Finding {

	var findings []Finding

	// Potentially add a min_file_size to flag and prompt user to add one
	// Default is 100mb for now
	var file_size_flag = int64(100 * 1024 * 1024)

	for _, file := range files {

		dangerousExts := []string{".exe", ".bat", ".ps1", ".sh"}
		for _, ext := range dangerousExts {
			if file.Ext == ext {
				findings = append(findings, Finding{
					Path:   file.Path,
					Reason: "Potentially dangerous file extension",
				})
			}
		}

		if file.IsHidden {
			findings = append(findings, Finding{
				Path:   file.Path,
				Reason: "Hidden file",
			})
		}

		if time.Since(file.ModTime) < 20*time.Minute {
			findings = append(findings, Finding{
				Path:   file.Path,
				Reason: "Recently modified",
			})
		}

		if file.Size > file_size_flag {
			findings = append(findings, Finding{
				Path:   file.Path,
				Reason: "Large file",
			})
		}

		if strings.Count(file.Path, ".") > 1 {
			findings = append(findings, Finding{
				Path:   file.Path,
				Reason: "Multiple Extensions",
			})
		}
	}

	return findings

}
