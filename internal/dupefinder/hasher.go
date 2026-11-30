package dupfinder

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
)

func HashFile(path string) (string, error) {
	file, err := os.Open(path)

	checkError(err)

	defer file.Close()

	hash := sha256.New()

	_, err = io.Copy(hash, file)

	if err != nil {
		return "", err
	}

	return fmt.Sprint("%x", hash.Sum(nil)), nil
}
