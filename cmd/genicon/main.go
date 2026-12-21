// Command genicon writes the AppLoad launcher icon; build.ps1 runs it so the
// icon is drawn by the same code as the dashboard and never drifts.
package main

import (
	"fmt"
	"image/png"
	"os"

	"remarkablepro-display/internal/ui/layout"
	"remarkablepro-display/internal/ui/paint"
)

// iconSize matches the icons AppLoad's own apps ship (512 by 512, measured
// on the tablet).
const iconSize = 512

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: genicon <output.png>")
		os.Exit(2)
	}
	if err := write(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func write(path string) error {
	p, err := paint.New(layout.Landscape)
	if err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, p.Icon(iconSize)); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
