package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

const (
	appName    = "my-cli-tool"
	appVersion = "0.1.0"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "greet":
		if err := runGreet(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "version", "-v", "--version":
		fmt.Printf("%s %s\n", appName, appVersion)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		usage()
		os.Exit(1)
	}
}

func runGreet(args []string) error {
	fs := flag.NewFlagSet("greet", flag.ContinueOnError)
	name := fs.String("name", "world", "name to greet")
	upper := fs.Bool("upper", false, "print the greeting in upper case")

	if err := fs.Parse(args); err != nil {
		return err
	}

	msg := fmt.Sprintf("Hello, %s!", *name)
	if *upper {
		msg = strings.ToUpper(msg)
	}

	fmt.Println(msg)
	return nil
}

func usage() {
	fmt.Printf(`%s %s

Usage:
  %s <command> [flags]

Commands:
  greet      Print a greeting
  version    Print version information
  help       Show this help

Examples:
  %s greet --name Alice
  %s greet --name Alice --upper
  %s version
`, appName, appVersion, appName, appName, appName, appName)
}
