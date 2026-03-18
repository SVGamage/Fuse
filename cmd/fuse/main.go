package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

const defaultTarget = "./examples/basic"

var exampleAliases = map[string]string{
	"basic":      "./examples/basic",
	"groups":     "./examples/groups",
	"middleware": "./examples/middleware",
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		printUsage(os.Stderr)
		return 2
	}

	switch args[0] {
	case "run":
		return runCommand(args[1:])
	case "build":
		return buildCommand(args[1:])
	case "test":
		return testCommand(args[1:])
	case "help", "-h", "--help":
		printUsage(os.Stdout)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "fuse: unknown command %q\n\n", args[0])
		printUsage(os.Stderr)
		return 2
	}
}

func runCommand(args []string) int {
	pkgArgs, appArgs := splitAtDoubleDash(args)
	if len(pkgArgs) == 0 {
		pkgArgs = []string{defaultTarget}
	}

	goArgs := []string{"run"}
	for _, arg := range pkgArgs {
		goArgs = append(goArgs, resolveTarget(arg))
	}
	if len(appArgs) > 0 {
		goArgs = append(goArgs, "--")
		goArgs = append(goArgs, appArgs...)
	}

	return execGo(goArgs)
}

func buildCommand(args []string) int {
	if len(args) == 0 {
		args = []string{defaultTarget}
	}

	goArgs := []string{"build"}
	for _, arg := range args {
		goArgs = append(goArgs, resolveTarget(arg))
	}

	return execGo(goArgs)
}

func testCommand(args []string) int {
	goArgs := []string{"test"}
	if len(args) == 0 {
		goArgs = append(goArgs, "./...")
	} else {
		goArgs = append(goArgs, args...)
	}

	return execGo(goArgs)
}

func resolveTarget(arg string) string {
	if target, ok := exampleAliases[arg]; ok {
		return target
	}

	return arg
}

func splitAtDoubleDash(args []string) ([]string, []string) {
	for i, arg := range args {
		if arg == "--" {
			return args[:i], args[i+1:]
		}
	}

	return args, nil
}

func execGo(args []string) int {
	cmd := exec.Command("go", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode()
		}

		fmt.Fprintf(os.Stderr, "fuse: failed to execute go %v: %v\n", args, err)
		return 1
	}

	return 0
}

func printUsage(out *os.File) {
	_, _ = fmt.Fprintln(out, "Fuse CLI")
	_, _ = fmt.Fprintln(out, "")
	_, _ = fmt.Fprintln(out, "Usage:")
	_, _ = fmt.Fprintln(out, "  fuse run [target|alias] [-- appArgs...]")
	_, _ = fmt.Fprintln(out, "  fuse build [target|alias]")
	_, _ = fmt.Fprintln(out, "  fuse test [go test args...]")
	_, _ = fmt.Fprintln(out, "")
	_, _ = fmt.Fprintln(out, "Aliases:")
	_, _ = fmt.Fprintln(out, "  basic, groups, middleware")
	_, _ = fmt.Fprintln(out, "")
	_, _ = fmt.Fprintln(out, "Examples:")
	_, _ = fmt.Fprintln(out, "  fuse run")
	_, _ = fmt.Fprintln(out, "  fuse run basic")
	_, _ = fmt.Fprintln(out, "  fuse run groups")
	_, _ = fmt.Fprintln(out, "  fuse build middleware")
	_, _ = fmt.Fprintln(out, "  fuse test")
	_, _ = fmt.Fprintln(out, "  fuse test -v -count=1 ./tests")
}
