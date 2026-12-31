// Package fonts embeds the TrueType fonts used by the PDF renderer, so that the module needs no font
// files at runtime. The DejaVu license notice is in LICENSE-DejaVu.txt next to the font.
package fonts

import _ "embed"

// DejaVuSans is DejaVu Sans, a Unicode font with the accented letters Spanish needs.
//
//go:embed DejaVuSans.ttf
var DejaVuSans []byte
