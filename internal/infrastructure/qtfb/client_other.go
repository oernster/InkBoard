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
func Open(int32, application.Logger) (*Screen, error) { return nil, ErrUnsupported }

// Show always fails off Linux.
func (*Screen) Show(*image.RGBA, domain.Rotation) error { return ErrUnsupported }

// Taps never delivers off Linux.
func (*Screen) Taps() <-chan image.Point { return nil }

// Closed never closes off Linux.
func (*Screen) Closed() <-chan struct{} { return nil }

// Close does nothing off Linux.
func (*Screen) Close() {}
