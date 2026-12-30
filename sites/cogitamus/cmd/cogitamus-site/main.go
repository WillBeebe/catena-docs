// Command cogitamus-site emits the static Cogitamus site into site/dist.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/WillBeebe/catena-docs/sites/cogitamus/site"
)

func main() {
	defaultSite := filepath.Join(".", "site")
	if _, err := os.Stat(filepath.Join(defaultSite, "index.html")); err != nil {
		if _, errHere := os.Stat("index.html"); errHere == nil {
			defaultSite = "."
		}
	}

	siteFlag := flag.String("site", defaultSite, "path to site directory")
	outFlag := flag.String("out", "", "output directory (defaults to <site>/dist)")
	check := flag.Bool("check", false, "verify a temporary build without writing dist")
	flag.Parse()

	siteDir, err := filepath.Abs(*siteFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "site build:", err)
		os.Exit(1)
	}
	outDir := *outFlag
	if *check {
		outDir, err = os.MkdirTemp("", "cogitamus-check-")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer os.RemoveAll(outDir)
	}
	if outDir == "" {
		outDir = filepath.Join(siteDir, "dist")
	} else if outDir, err = filepath.Abs(outDir); err != nil {
		fmt.Fprintln(os.Stderr, "site build:", err)
		os.Exit(1)
	}

	if err := site.Build(siteDir, outDir); err != nil {
		fmt.Fprintln(os.Stderr, "site build:", err)
		os.Exit(1)
	}
}
