package tests

import (
	"testing"

	"webtyp.com/view"
)

// The module asks for a card; once the renderer connects the cards, the request reaches it.
func TestCardFocus_ShowsTheCardTheModuleAsksFor(t *testing.T) {
	var shown string
	f := view.NewCardFocus()
	f.ConnectCards(func() { shown = "primary" }, func() { shown = "secondary" })
	f.ShowPrimary()
	if shown != "primary" {
		t.Fatalf("ShowPrimary showed %q", shown)
	}
	f.ShowSecondary()
	if shown != "secondary" {
		t.Fatalf("ShowSecondary showed %q", shown)
	}
}

// A card asked for before the screen is drawn is not lost: it is shown when the renderer connects the cards.
func TestCardFocus_KeepsARequestMadeBeforeTheScreenIsDrawn(t *testing.T) {
	var shown string
	f := view.NewCardFocus()
	f.ShowPrimary()
	f.ConnectCards(func() { shown = "primary" }, func() { shown = "secondary" })
	if shown != "primary" {
		t.Fatalf("the request made before drawing was lost, shown %q", shown)
	}
}
