package view

import (
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/lang"
	"webtyp.com/model"
)

// Screen is one entry a module offers to the app's menu, declared as data: the
// module says WHAT it shows and the app's renderer (appkit, with platformd and
// crudview) decides HOW. A module that declares its screens this way does not
// import any renderer, so a renderer release never forces a module release.
//
// The renderer draws the same outline around every screen and puts the content in
// cards it draws: one (PrimaryCard) or two (PrimaryCard and SecondaryCard). Each
// card scrolls inside itself. A module never draws a frame, a card or a scroll area.
//
// A Screen is either a leaf or a group (it has Children):
//
//   - list leaf: ID, Label, Icon, Permission and Presenter are required. The
//     renderer makes its cards (the form as PrimaryCard, search/list/actions as SecondaryCard).
//     Its help text is the Presenter's Description() (view.WithDescription),
//     never a second copy here.
//   - card leaf: ID, Label, Icon, Permission, PrimaryCard and Help are required;
//     SecondaryCard and Focus are optional. For a screen that is not a list.
//   - group: ID, Label, Icon, Help and Children are required; it has no
//     Presenter, cards or Permission of its own — the menu shows it only when
//     the user may see at least one child, and opening it opens the first one.
//
// Example:
//
//	view.Screen{ID: "booking", Label: "Booking", Icon: "booking", Permission: "reservation",
//		Help: descBooking, PrimaryCard: bookingFlow}
//
//	focus := view.NewCardFocus()
//	view.Screen{ID: "encounter", Label: "Encounter", Icon: "encounter", Permission: "encounter",
//		Help: descEncounter, PrimaryCard: form, SecondaryCard: view.SecondaryCard{Controls: picker, List: today}, Focus: focus}
type Screen struct {
	ID            string         // menu route and identity, unique in the app
	Label         lang.Text      // menu text
	Icon          string         // sprite symbol id (the value of an svg.Icon)
	Permission    model.Resource // leaf only: the resource the screen needs
	Presenter     Presenter      // leaf only: the records the screen lists and edits
	OptionSources []Presenter    // optional: presenters that feed Field.Options/Ref selects without adding a menu entry
	PrimaryCard   dom.Component  // leaf only, instead of Presenter: what goes in the primary card
	SecondaryCard SecondaryCard  // optional with PrimaryCard: the secondary card; the zero value is no secondary card
	Focus         *CardFocus     // optional with SecondaryCard: lets the module choose which card a phone shows
	Help          lang.Text      // group, or a card leaf: what the screen is for
	Children      []Screen       // group only
}

// CardSplit chooses how a two-card screen divides the desktop width between
// PrimaryCard and SecondaryCard. The zero value (SplitTwoThirds) gives two
// thirds to PrimaryCard and one third to SecondaryCard, the default for
// form-plus-list screens.
type CardSplit uint8

const (
	SplitTwoThirds     CardSplit = iota // 2/3 primary, 1/3 secondary (default)
	SplitHalf                           // 1/2 primary, 1/2 secondary
	SplitThreeQuarters                  // 3/4 primary, 1/4 secondary
	SplitOneThird                       // 1/3 primary, 2/3 secondary: the secondary card carries the heavier work
)

// SecondaryCard is the secondary card of a two-card screen, in three bands the renderer stacks: Controls on top
// (a search, a picker), List in the middle (it scrolls inside the card), Footer at the bottom (actions). List is
// required; Controls, Footer and Split are optional.
//
//	view.SecondaryCard{Controls: patientPicker, List: todayList}
type SecondaryCard struct {
	Controls dom.Component
	List     dom.Component
	Footer   dom.Component
	Split    CardSplit // optional: desktop width split between PrimaryCard and SecondaryCard (default SplitTwoThirds)
}

// isEmpty reports the zero value: the screen has no secondary card.
func (a SecondaryCard) isEmpty() bool {
	return a.Controls == nil && a.List == nil && a.Footer == nil && a.Split == 0
}

const (
	errScreenNoID         = "view: screen has no ID"
	errScreenNoLabel      = "view: screen has no Label: "
	errScreenNoIcon       = "view: screen has no Icon: "
	errLeafNoPresenter    = "view: screen without Children needs a Presenter or a PrimaryCard: "
	errLeafBoth           = "view: screen cannot have both a Presenter and a PrimaryCard: "
	errLeafNoPermission   = "view: screen with a Presenter needs a Permission: "
	errLeafHasHelp        = "view: screen with a Presenter takes its help from Presenter.Description (view.WithDescription), not Help: "
	errPrimaryNoHelp      = "view: screen with a PrimaryCard needs Help: "
	errSecondaryNoPrimary = "view: a SecondaryCard needs a PrimaryCard: "
	errSecondaryNoList    = "view: a SecondaryCard needs its List: "
	errFocusNoSecondary   = "view: Focus chooses between two cards and needs a SecondaryCard: "
	errGroupHasPresenter  = "view: screen with Children cannot have a Presenter, cards or Permission: "
	errGroupNoHelp        = "view: screen with Children needs Help: "
)

// Validate reports the first rule a Screen (and its children) breaks, naming
// the screen. A renderer calls it before drawing anything: a malformed screen
// is a startup error, never a silently empty menu entry.
//
// Example: if err := s.Validate(); err != nil { return err }
func (s Screen) Validate() error {
	if s.ID == "" {
		return fmt.Err(errScreenNoID)
	}
	if s.Label == "" {
		return fmt.Err(errScreenNoLabel + s.ID)
	}
	if s.Icon == "" {
		return fmt.Err(errScreenNoIcon + s.ID)
	}
	if len(s.Children) > 0 {
		if s.Presenter != nil || s.PrimaryCard != nil || !s.SecondaryCard.isEmpty() || s.Focus != nil || s.Permission != "" {
			return fmt.Err(errGroupHasPresenter + s.ID)
		}
		if s.Help == "" {
			return fmt.Err(errGroupNoHelp + s.ID)
		}
		for _, c := range s.Children {
			if err := c.Validate(); err != nil {
				return err
			}
		}
		return nil
	}
	if !s.SecondaryCard.isEmpty() && s.PrimaryCard == nil {
		return fmt.Err(errSecondaryNoPrimary + s.ID)
	}
	if s.Presenter != nil && s.PrimaryCard != nil {
		return fmt.Err(errLeafBoth + s.ID)
	}
	if s.Presenter == nil && s.PrimaryCard == nil {
		return fmt.Err(errLeafNoPresenter + s.ID)
	}
	if s.Permission == "" {
		return fmt.Err(errLeafNoPermission + s.ID)
	}
	if s.PrimaryCard != nil {
		if s.Help == "" {
			return fmt.Err(errPrimaryNoHelp + s.ID)
		}
		if !s.SecondaryCard.isEmpty() && s.SecondaryCard.List == nil {
			return fmt.Err(errSecondaryNoList + s.ID)
		}
		if s.Focus != nil && s.SecondaryCard.isEmpty() {
			return fmt.Err(errFocusNoSecondary + s.ID)
		}
		return nil
	}
	if s.Help != "" {
		return fmt.Err(errLeafHasHelp + s.ID)
	}
	return nil
}
