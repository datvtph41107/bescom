package main

import (
	"log"
	"os"

	"github.com/datvtph41107/bescom"
)

func main() {
	if err := bescom.Run(); err != nil {
		log.Printf("application failed: %v", err)
		os.Exit(1)
	}
}
