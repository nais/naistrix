package output

import (
	"github.com/pterm/pterm"
	"github.com/savioxavier/termlink"
)

var supportsHyperlinks = termlink.SupportsHyperlinks

// Link represents a terminal hyperlink.
//
// It renders as a clickable hyperlink when styling is enabled and the terminal
// supports hyperlinks. Otherwise, such as with --no-colors or when output is
// not a terminal, it renders only the name.
type Link struct {
	// Name is the display text for the link.
	Name string `json:"name"`
	// URL is the target of the link. If empty, only the [Link.Name] is rendered.
	URL string `json:"url"`
}

// NewLink creates a new [Link].
func NewLink(name, url string) Link {
	return Link{
		Name: name,
		URL:  url,
	}
}

// String returns a string representation of the link.
func (l Link) String() string {
	if l.URL == "" {
		return l.Name
	}

	if !pterm.RawOutput && supportsHyperlinks() {
		return termlink.Link(l.Name, l.URL)
	}

	return l.Name
}
