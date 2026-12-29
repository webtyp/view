package tests

import (
	"strings"
	"testing"

	"webtyp.com/dom"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

type fakeComponent struct{ dom.Element }

func comp() dom.Component { return &fakeComponent{} }

func leafPresenter() view.Presenter {
	return view.New(&conformance.FakeLister{}, &conformance.MockRecord{})
}

func leaf(id string) view.Screen {
	return view.Screen{ID: id, Label: "Services", Icon: "services", Permission: "service", Presenter: leafPresenter()}
}

// A module's screens as the renderer receives them: a group with two leaves.
func TestScreen_ValidGroupAndLeaves(t *testing.T) {
	services := leaf("catalog.services")
	group := view.Screen{
		ID: "catalog", Label: "Catalog", Icon: "catalog", Help: "Services and their specialties.",
		Children: []view.Screen{services, leaf("catalog.specialties")},
	}
	if err := group.Validate(); err != nil {
		t.Fatalf("valid group rejected: %v", err)
	}
}

func TestScreen_ValidCardLeaf(t *testing.T) {
	leaf := view.Screen{
		ID:          "booking",
		Label:       "Booking",
		Icon:        "booking",
		Permission:  "reservation",
		Help:        "Book an appointment.",
		PrimaryCard: comp(),
	}
	if err := leaf.Validate(); err != nil {
		t.Fatalf("valid one-card leaf rejected: %v", err)
	}
	twoCards := leaf
	twoCards.SecondaryCard = view.SecondaryCard{Controls: comp(), List: comp(), Footer: comp()}
	twoCards.Focus = view.NewCardFocus()
	if err := twoCards.Validate(); err != nil {
		t.Fatalf("valid two-card leaf rejected: %v", err)
	}

	group := view.Screen{
		ID:       "g",
		Label:    "G",
		Icon:     "g",
		Help:     "h",
		Children: []view.Screen{leaf},
	}
	if err := group.Validate(); err != nil {
		t.Fatalf("valid group containing a card leaf rejected: %v", err)
	}
}

func TestScreen_InvalidShapesNameTheScreen(t *testing.T) {
	noPermission := leaf("x")
	noPermission.Permission = ""
	leafWithHelp := leaf("x")
	leafWithHelp.Help = "dup"
	groupWithPresenter := view.Screen{ID: "g", Label: "G", Icon: "g", Help: "h", Presenter: leafPresenter(), Children: []view.Screen{leaf("x")}}
	groupNoHelp := view.Screen{ID: "g", Label: "G", Icon: "g", Children: []view.Screen{leaf("x")}}
	badChild := view.Screen{ID: "g", Label: "G", Icon: "g", Help: "h", Children: []view.Screen{noPermission}}

	compBoth := leaf("x")
	compBoth.PrimaryCard = comp()
	compNoHelp := view.Screen{ID: "x", Label: "X", Icon: "x", Permission: "p", PrimaryCard: comp()}
	compNoPermission := view.Screen{ID: "x", Label: "X", Icon: "x", PrimaryCard: comp(), Help: "h"}
	groupWithComponent := view.Screen{ID: "g", Label: "G", Icon: "g", Help: "h", PrimaryCard: comp(), Children: []view.Screen{leaf("x")}}
	secondaryNoPrimary := leaf("x")
	secondaryNoPrimary.SecondaryCard = view.SecondaryCard{List: comp()}
	secondaryNoList := view.Screen{ID: "x", Label: "X", Icon: "x", Permission: "p", Help: "h", PrimaryCard: comp(), SecondaryCard: view.SecondaryCard{Controls: comp()}}
	focusNoSecondary := view.Screen{ID: "x", Label: "X", Icon: "x", Permission: "p", Help: "h", PrimaryCard: comp(), Focus: view.NewCardFocus()}
	floatingOnPrimary := view.Screen{ID: "x", Label: "X", Icon: "x", Permission: "p", Help: "h", PrimaryCard: comp(), FloatingOver: &view.FloatingStage{Stage: comp()}}
	floatingNoStage := leaf("x")
	floatingNoStage.FloatingOver = &view.FloatingStage{}
	floatingBadCompanion := leaf("x")
	floatingBadCompanion.FloatingOver = &view.FloatingStage{Stage: comp(), Companions: []view.FloatingCompanion{{Label: "Settings"}}}
	floatingTwoInOne := leaf("x")
	floatingTwoInOne.FloatingOver = &view.FloatingStage{Stage: comp(), Companions: []view.FloatingCompanion{{Label: "Settings", Presenter: leafPresenter(), Card: comp()}}}
	floatingValid := leaf("x")
	floatingValid.FloatingOver = &view.FloatingStage{Stage: comp(), Companions: []view.FloatingCompanion{{Label: "Settings", Presenter: leafPresenter()}, {Label: "Search", Card: comp()}}}
	if err := floatingValid.Validate(); err != nil {
		t.Fatalf("valid FloatingOver screen rejected: %v", err)
	}

	cases := []struct {
		name   string
		screen view.Screen
		want   string
	}{
		{"no id", view.Screen{}, "no ID"},
		{"no label", view.Screen{ID: "x"}, "no Label: x"},
		{"no icon", view.Screen{ID: "x", Label: "X"}, "no Icon: x"},
		{"leaf without presenter", view.Screen{ID: "x", Label: "X", Icon: "x"}, "needs a Presenter or a PrimaryCard: x"},
		{"both", compBoth, "both a Presenter and a PrimaryCard: x"},
		{"primary without help", compNoHelp, "with a PrimaryCard needs Help: x"},
		{"primary without permission", compNoPermission, "needs a Permission: x"},
		{"secondary without primary", secondaryNoPrimary, "needs a PrimaryCard: x"},
		{"secondary without list", secondaryNoList, "needs its List: x"},
		{"focus without secondary", focusNoSecondary, "needs a SecondaryCard: x"},
		{"floating on primary", floatingOnPrimary, "FloatingOver requires a Presenter: x"},
		{"floating without stage", floatingNoStage, "FloatingOver requires a Stage: x"},
		{"floating bad companion", floatingBadCompanion, "requires a Label and either a Presenter or a Card: x"},
		{"floating companion with both", floatingTwoInOne, "requires a Label and either a Presenter or a Card: x"},
		{"leaf without permission", noPermission, "needs a Permission: x"},
		{"leaf with Help", leafWithHelp, "not Help: x"},
		{"group with presenter", groupWithPresenter, "cannot have a Presenter, cards or Permission: g"},
		{"group with a card", groupWithComponent, "cannot have a Presenter, cards or Permission: g"},
		{"group without help", groupNoHelp, "needs Help: g"},
		{"invalid child", badChild, "needs a Permission: x"},
	}
	for _, c := range cases {
		err := c.screen.Validate()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error containing %q", c.name, err, c.want)
		}
	}
}
