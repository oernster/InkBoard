module remarkablepro-display

go 1.26.0

require (
	golang.org/x/image v0.43.0
	remarkablepro-common v0.0.0
)

// The shared code is a sibling clone, so a build needs both side by side
// (REQUIREMENTS.md C-5 in the newspaper; DEVELOPMENT.md here).
replace remarkablepro-common => ../reMarkablePro-common

require (
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)
