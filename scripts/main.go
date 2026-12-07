package main

import (
	"cc260717/cmd/cc/util"
	"fmt"
	"os"
	"os/exec"
)

const BIN_PATH = "./bin"

var app_srcdir_map = map[string]string{
	"mycc": "./cmd/cc",
}

func main() {
	command := os.Args[1]
	rest := os.Args[2:]

	switch command {
	case "test":
		test(rest)
	case "build":
		build(rest)
	default:
		print_help()
	}
}

func test(args []string) {
	app_name := args[0]
	srcdir, ok := app_srcdir_map[app_name]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown app \"%s\"\n", app_name)
		os.Exit(1)
	}

	run("go", "generate", "./...")
	run("go", "fmt", srcdir+"/...")
	run("go", "vet", srcdir+"/...")
	run("go", "test", srcdir+"/...")
}
func build(args []string) {
	app_name := args[0]
	srcdir, ok := app_srcdir_map[app_name]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown app \"%s\"\n", app_name)
		os.Exit(1)
	}

	// we generate, vet, test source code all in test(), and assume that
	// the makefile will always invoke test() before build(),
	// so in build() we only build the binary
	run("go", "build", "-o", BIN_PATH+"/"+app_name, srcdir)
}

func print_help() {
	fmt.Printf("help message")
}

func run(name string, args ...string) {
	cmd := exec.Command(name, args...)

	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	if err := cmd.Run(); err != nil {
		util.Exit_with_error(err)
		os.Exit(1)
	}
}
