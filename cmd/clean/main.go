// Command clean removes only known dotctl build outputs from this checkout.
// Run through "go run" so Windows can remove the checkout's dotctl.exe.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	dry := flag.Bool("dry-run", false, "list files without removing them")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/clean [--dry-run]")
		os.Exit(2)
	}
	if err := clean(".", *dry, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "clean:", err)
		os.Exit(1)
	}
}

func outputs() []string {
	paths := []string{"dotctl", "dotctl.exe", "dist/SHA256SUMS", "coverage.out", "coverage.html"}
	for _, platform := range []string{"linux", "darwin", "windows"} {
		for _, arch := range []string{"amd64", "arm64"} {
			name := "dist/dotctl-" + platform + "-" + arch
			if platform == "windows" {
				name += ".exe"
			}
			paths = append(paths, name)
		}
	}
	// go test -c writes into the working directory. A package can also be
	// built from inside its own directory.
	for _, pkg := range []string{"cmd/dotctl", "cmd/clean", "internal/config", "internal/syncer", "internal/txn", "internal/tui"} {
		name := filepath.Base(pkg)
		for _, ext := range []string{".test", ".test.exe"} {
			paths = append(paths, name+ext, pkg+"/"+name+ext)
		}
		if strings.HasPrefix(pkg, "cmd/") {
			paths = append(paths, pkg+"/"+name, pkg+"/"+name+".exe", pkg+"/main", pkg+"/main.exe")
		}
		paths = append(paths, pkg+"/test.out", pkg+"/build.out", pkg+"/coverage.out")
	}
	return append(paths, "test.out", "build.out")
}

func clean(dir string, dryRun bool, out io.Writer) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	mod, err := root.ReadFile("go.mod")
	line, _, _ := strings.Cut(string(mod), "\n")
	if err != nil || strings.TrimSpace(line) != "module github.com/tianshihao/dotfiles" {
		return errors.New("run from the dotfiles repository root")
	}
	for _, name := range []string{"cmd/dotctl/main.go", "dotfiles.yaml"} {
		if f, err := root.Lstat(name); err != nil || !f.Mode().IsRegular() {
			return fmt.Errorf("missing repository file %s", name)
		}
	}

	// Inspect each path component first, including directories. No recursive
	// removal, globbing, external caches or paths from configuration files.
	var files []string
	for _, name := range outputs() {
		components := strings.Split(name, "/")
		for i := range components {
			p := filepath.Join(components[:i+1]...)
			st, err := root.Lstat(p)
			if errors.Is(err, fs.ErrNotExist) {
				break
			}
			if err != nil {
				return err
			}
			if i < len(components)-1 {
				if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
					return fmt.Errorf("not a regular directory: %s", p)
				}
				continue
			}
			if !st.Mode().IsRegular() {
				return fmt.Errorf("not a regular file: %s", p)
			}
			files = append(files, p)
		}
	}
	for _, p := range files {
		if !dryRun {
			if err := root.Remove(p); err != nil {
				return err
			}
		}
		fmt.Fprintln(out, p)
	}
	if len(files) == 0 {
		fmt.Fprintln(out, "No build outputs found.")
	}
	return nil
}
