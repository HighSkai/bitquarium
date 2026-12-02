// Command mkicon writes Bitquarium's icon as an .ico file for the exe
// resources; the release workflow runs it before go-winres.
package main

import (
	"fmt"
	"os"

	"github.com/HighSkai/bitquarium/internal/icon"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: mkicon out.ico")
		os.Exit(2)
	}
	if err := os.WriteFile(os.Args[1], icon.ICO(1, 2, 3, 16), 0o644); err != nil { // 16, 32, 48 and 256 px
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
