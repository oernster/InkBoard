// Package inkboard holds the files built into InkBoard from the repository's
// root, for its About and Licence screens (FR-033 amendment 5) and its
// launcher icon: the AppLoad manifest that names it, its logo and its
// licence, with the subtitle About shows under its name (FR-033 amendment 6). A Go package
// can embed only files at or below its own folder, which is why this one
// sits here; only the composition root imports it.
package inkboard

import _ "embed" // the files below

// Manifest is the AppLoad manifest, which names the app.
//
//go:embed appload/external.manifest.json
var Manifest []byte

// Logo is the app's logo, a PNG.
//
//go:embed assets/app-icon.png
var Logo []byte

// Licence is the licence the app is released under.
//
//go:embed LICENSE
var Licence string

// Version is the VERSION file's text: the one place the app's version is
// written, read here by About and the log alike.
//
//go:embed VERSION
var Version string

// Subtitle is the line About shows under the app's name.
const Subtitle = "Your world at a glance"

// LicenceAddress is where Licence is published.
const LicenceAddress = "https://www.gnu.org/licenses/gpl-3.0.html"
