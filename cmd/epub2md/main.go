// Command epub2md converts an EPUB file to Markdown.
package main

import (
	"os"

	"github.com/hbien/epub2md/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
