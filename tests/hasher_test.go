package main

import (
	"os"
	"testing"
)

func TestHashFile(t *testing.T) {
	content := []byte("hello world")

	tmpFile, err := os.CreateTemp("", "hasher-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write(content)
	if err != nil {
		t.Fatal(err)
	}

	tmpFile.Close()

	hash, err := HashFile(tmpFile.Name())
	if err != nil {
		t.Fatal(err)
	}

	expected := "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9"

	if hash != expected {
		t.Errorf("expected %s, got %s", expected, hash)
	}
}
