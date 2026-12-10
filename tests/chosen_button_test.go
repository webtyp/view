package tests

import (
	"testing"

	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

func TestPeopleDoNotCreate_HidesSaverCapability(t *testing.T) {
	p := view.New(&conformance.FakeLister{}, &conformance.MockRecord{}, view.PeopleDoNotCreate())
	if _, ok := p.(view.Saver); ok {
		t.Fatal("PeopleDoNotCreate must hide view.Saver even when the lister implements it")
	}
	if _, ok := p.(view.Updater); !ok {
		t.Fatal("PeopleDoNotCreate must keep view.Updater")
	}
}

func TestChosenButton_RunsThroughCallerListerAndReloads(t *testing.T) {
	caller := &recordCaller{}
	rc := view.NewRecords().Caller(caller)
	lister := view.NewCallerLister(rc, view.Ops{Module: "m"}, newMockList)
	opSettle := router.Operation{Module: "m", Entity: "mock", Action: model.Update}

	var gotChosen model.Model
	p := view.New(lister, &conformance.MockRecord{},
		view.PeopleDoNotCreate(),
		view.WithButtonForChosen(view.ChosenButton{
			Operation: opSettle,
			Label:     "Settle",
			Args: func(chosen model.Model) model.Encodable {
				gotChosen = chosen
				return chosen
			},
		}),
	)

	ca := p.(view.ChosenActioner)
	if len(ca.ChosenButtons()) != 1 || ca.ChosenButtons()[0].Label != "Settle" {
		t.Fatalf("ChosenButtons = %v", ca.ChosenButtons())
	}

	chosen := &conformance.MockRecord{ID: "1", Name: "Alice"}
	var runErr error
	ca.RunForChosen(opSettle, chosen, func(err error) { runErr = err })
	if runErr != nil {
		t.Fatalf("RunForChosen: %v", runErr)
	}
	if gotChosen != chosen {
		t.Fatalf("Args did not receive the chosen record")
	}
	// Expect 2 calls: the chosen button's op, followed by Reload (Read).
	if len(caller.calls) != 2 || caller.calls[0].op != opSettle {
		t.Fatalf("calls = %v, want [%v, read]", caller.calls, opSettle)
	}
}

func TestChosenButton_ValidationAndErrors(t *testing.T) {
	assertPanic(t, "view: WithButtonForChosen: ChosenButton.Operation must be a valid router.Operation", func() {
		view.New(&conformance.FakeLister{}, &conformance.MockRecord{}, view.WithButtonForChosen(view.ChosenButton{Label: "Settle"}))
	})
	assertPanic(t, "view: WithButtonForChosen: ChosenButton.Label is required", func() {
		op := router.Operation{Module: "m", Entity: "e", Action: model.Update}
		view.New(&conformance.FakeLister{}, &conformance.MockRecord{}, view.WithButtonForChosen(view.ChosenButton{Operation: op}))
	})

	op := router.Operation{Module: "m", Entity: "e", Action: model.Update}
	p := view.New(&conformance.FakeLister{}, &conformance.MockRecord{},
		view.WithButtonForChosen(view.ChosenButton{Operation: op, Label: "Settle"}))
	ca := p.(view.ChosenActioner)

	var err error
	ca.RunForChosen(op, nil, func(e error) { err = e })
	if err == nil {
		t.Fatal("RunForChosen with nil record must fail")
	}
	other := router.Operation{Module: "m", Entity: "other", Action: model.Update}
	ca.RunForChosen(other, &conformance.MockRecord{ID: "1"}, func(e error) { err = e })
	if err == nil {
		t.Fatal("RunForChosen with undeclared operation must fail")
	}
}
