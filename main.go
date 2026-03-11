package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) >= 3 {
		runCLI()
		return
	}
	runGUI()
}

func runCLI() {
	text := os.Args[1]
	outPath := os.Args[2]
	size := 500
	if len(os.Args) >= 4 {
		if s, err := strconv.Atoi(os.Args[3]); err == nil {
			size = s
		}
	}

	data, err := GenerateQR(text, size)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generando QR: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(outPath, data, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error escribiendo archivo: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("QR generado: %s (%dx%d)\n", outPath, size, size)
}
