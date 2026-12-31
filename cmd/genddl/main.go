package main

import (
	"log"
	"os"
	"runtime/debug"

	"github.com/mackee/go-genddl/internal/genddl"
)

// Version is set by the linker in release binaries.
var Version string

// version returns the linker-provided version, or the module version recorded by
// the go command for binaries built with go tool, go install or go run.
func version(info *debug.BuildInfo) string {
	if Version != "" {
		return Version
	}
	if info == nil || info.Main.Version == "" {
		return "unknown"
	}
	return info.Main.Version
}

func main() {
	info, _ := debug.ReadBuildInfo()
	// go generate sets GOFILE. Without it, read the current directory.
	if err := genddl.Run(os.Getenv("GOFILE"), os.Args[1:], version(info)); err != nil {
		log.Fatalf("[ERROR] %s", err)
	}
}
