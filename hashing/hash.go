package hashing

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

func ComputerFileHash(filepath string) (string, error) {
	file, err := os.Open(filepath)

	if err != nil {
		return "", err
	}

	defer file.Close()

	hasher := sha256.New()

	_, err = io.Copy(hasher, file)
	if err != nil {
		return "", err
	}

	hashBytes := hasher.Sum(nil)
	hashString := hex.EncodeToString(hashBytes)

	return hashString, nil
}

// Compare against known
// Add hashes to collected if not in known
