package main

import (
	"fmt"
	"os"

	"github.com/anutron/takk/internal/brand"
)

const version = "dev"

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		printHelp()
		return
	}

	if len(args) == 1 {
		switch args[0] {
		case "help", "-h", "--help":
			printHelp()
			return
		case "version", "--version":
			fmt.Printf("%s %s\n", brand.Name, version)
			return
		}
	}

	fmt.Fprintf(os.Stderr, "usage: %s [--help | --version]\n", brand.Name)
	os.Exit(2)
}

func printHelp() {
	fmt.Printf("Usage: %s [--help | --version]\n\n", brand.Name)
	fmt.Println("  --help     Show usage")
	fmt.Println("  --version  Print the version")
}
