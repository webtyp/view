package view

// CardFocus lets a screen with two cards choose which one a phone shows; on a wide screen both are on view and
// it does nothing. The module creates it, puts it in Screen.Focus and calls ShowPrimary or ShowSecondary when the user
// moves between cards. A call made before the screen is drawn is kept and applied when the renderer connects it.
//
//	focus := view.NewCardFocus()
//	view.Screen{…, PrimaryCard: form, SecondaryCard: view.SecondaryCard{List: patients}, Focus: focus}
//	focus.ShowPrimary() // after a patient is picked
type CardFocus struct {
	showPrimary, showSecondary func()
	pending                    cardOnView
	startPrimary               bool
}

// cardOnView is the card a phone shows.
type cardOnView int

const (
	noCardRequested cardOnView = iota
	primaryCardOnView
	secondaryCardOnView
)

// NewCardFocus is the focus of one screen's two cards.
func NewCardFocus() *CardFocus { return &CardFocus{} }

// ShowPrimary brings the primary card into view on a phone.
func (f *CardFocus) ShowPrimary() {
	if f.showPrimary == nil {
		f.startPrimary = true
	}
	f.show(primaryCardOnView)
}

// ShowSecondary brings the secondary card into view on a phone.
func (f *CardFocus) ShowSecondary() { f.show(secondaryCardOnView) }

// StartsOnPrimary reports whether the module asked for the primary card before
// the screen was drawn, so the renderer can rest scroll position 0 on it in
// pure CSS on every visit (even after Deck unmounts and remounts the screen).
func (f *CardFocus) StartsOnPrimary() bool {
	return f != nil && f.startPrimary
}

func (f *CardFocus) show(card cardOnView) {
	switch {
	case card == primaryCardOnView && f.showPrimary != nil:
		f.showPrimary()
	case card == secondaryCardOnView && f.showSecondary != nil:
		f.showSecondary()
	default:
		f.pending = card // not drawn yet: applied by ConnectCards
	}
}

// ConnectCards is the renderer's half: it hands over how to show each card, and the card a module asked for
// before the screen was drawn is shown now. A module never calls it.
//
//	screen.Focus.ConnectCards(cards.ShowPrimary, cards.ShowSecondary)
func (f *CardFocus) ConnectCards(showPrimary, showSecondary func()) {
	f.showPrimary, f.showSecondary = showPrimary, showSecondary
	if f.pending != noCardRequested {
		card := f.pending
		f.pending = noCardRequested
		f.show(card)
	}
}
