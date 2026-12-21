// Command genicon writes the AppLoad launcher icon, drawn by the dashboard's
// own painter so it never drifts; build.ps1 runs it.
package main

import (
	"image"
	"os"

	"remarkablepro-common/infrastructure/genicon"
	"remarkablepro-common/ui/screens"

	"remarkablepro-display/internal/ui/layout"
	"remarkablepro-display/internal/ui/paint"
)

func main() {
	os.Exit(genicon.Run(os.Args[1:], func() (image.Image, error) {
		p, err := paint.New(layout.Landscape)
		if err != nil {
			return nil, err
		}
		return p.Icon(screens.IconSize), nil
	}, os.Stderr))
}
