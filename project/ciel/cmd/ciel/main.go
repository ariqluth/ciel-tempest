package main

import (
	"fmt"
	"os"

	"github.com/luthfi/ciel/internal/porcelain"
)

func main() {
	workDir, _ := os.Getwd()
	if err := porcelain.Execute(workDir, os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "ciel: %v\n", err)
		os.Exit(1)
	}
}
