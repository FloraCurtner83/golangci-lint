package main

import (
	"fmt"
	"os"

	"github.com/FloraCurtner83/golangci-lint/pkg/config"
)

func main() {
	cfgFile := ".golangci.yml"
	if _, err := os.Stat(cfgFile); os.IsNotExist(err) {
		cfgFile = ".golangci.yaml"
		if _, err := os.Stat(cfgFile); os.IsNotExist(err) {
			fmt.Println("No configuration file found.")
			return
		}
	}

	reader := config.NewReader(cfgFile)
	_, err := reader.Read()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Configuration loaded successfully.")
}
