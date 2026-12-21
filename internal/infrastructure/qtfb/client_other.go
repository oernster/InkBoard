//go:build !linux

package qtfb

import (
	"errors"
	"image"

	"remarkablepro-display/internal/application"
	"remarkablepro-display/internal/domain"
)

// ErrUnsupported reports that qtfb exists only on the tablet's Linux.
var ErrUnsupported = errors.New("qtfb needs Linux")

// Screen exists off Linux only so the package builds and vets everywhere.
type Screen struct{}

// Open always fails off Linux.
func Open(int32, image.Point, application.Logger) (*Screen, error) { return nil, ErrUnsupported }

// Show always fails off Linux.
func (*Screen) Show(*image.RGBA) error { return ErrUnsupported }

// Layout is landscape off Linux, where nothing is ever shown.
func (*Screen) Layout() domain.Layout { return domain.LayoutLandscape }

// Turns never signals off Linux.
func (*Screen) Turns() <-chan struct{} { return nil }

// Taps never delivers off Linux.
func (*Screen) Taps() <-chan image.Point { return nil }

// Closed never closes off Linux.
func (*Screen) Closed() <-chan struct{} { return nil }

// Close does nothing off Linux.
func (*Screen) Close() {}
