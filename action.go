package view

import (
	"webtyp.com/fmt"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/router"
)

// errUnknownActionPrefix is the exact message of SPECS §9 for an op no action declares.
const errUnknownActionPrefix = "view: Run: unknown action "

func errUnknownAction(op router.Operation) error { return fmt.Err(errUnknownActionPrefix + op.String()) }

// Action is a command an operator runs on the list as a whole. It is not an edit of a record: it has no form, it is usually not
// undoable, and its arguments come from the data on screen. Its operation is a CRUD operation on some model (a different
// permission is its own model).
type Action struct {
	Operation router.Operation // the operation the button runs, with its module
	Label     lang.Text        // button text (dictionary key)
	Confirm   lang.Text        // question asked before running; "" = runs on click
	// Args builds the op's arguments from the records of the last Reload. nil = the op takes no arguments.
	Args func(records []model.Model) model.Encodable
}

// Actioner is implemented by EVERY Presenter view.New returns.
type Actioner interface {
	Actions() []Action                         // the backend's actions; empty when it offers none
	Run(op router.Operation, done func(error)) // see behaviour below
}

// ActionRunner is the Lister-side half, implemented by the Lister NewCallerLister
// returns (and by any hand-written Lister that offers actions).
type ActionRunner interface {
	Actions() []Action
	RunAction(op router.Operation, args model.Encodable, done func(error))
}

// ChosenButton is a button shown below the chosen record in its detail panel. Clicking it runs Operation with the
// arguments Args builds from that record (after syncing any editable fields the person filled in).
type ChosenButton struct {
	Operation router.Operation // the operation the button runs, with its module
	Label     lang.Text        // button text (dictionary key)
	Confirm   lang.Text        // question asked before running; "" = runs on click
	// WhileRunning is told to the person when the button starts («Publishing…»); the screen's waiting stripe shows
	// meanwhile. "" = nothing is said.
	WhileRunning lang.Text
	// WhenDone is told when it finishes without error («Site published»). "" = nothing is said; an error is always told.
	WhenDone lang.Text
	// Args builds the op's arguments from the chosen record (with any editable fields synced into it).
	// nil = the op takes no arguments.
	Args func(chosen model.Model) model.Encodable
}

// ChosenActioner is implemented by EVERY Presenter view.New returns.
type ChosenActioner interface {
	ChosenButtons() []ChosenButton
	RunForChosen(op router.Operation, chosen model.Model, done func(error))
}

// Compile-time checks that every presenter variant implements Actioner and ChosenActioner.
var (
	_ Actioner = (*core)(nil)
	_ Actioner = (*saveable)(nil)
	_ Actioner = (*updatable)(nil)
	_ Actioner = (*deletable)(nil)
	_ Actioner = (*saveableUpdatable)(nil)
	_ Actioner = (*saveableDeletable)(nil)
	_ Actioner = (*updatableDeletable)(nil)
	_ Actioner = (*crudPresenter)(nil)

	_ ChosenActioner = (*core)(nil)
	_ ChosenActioner = (*saveable)(nil)
	_ ChosenActioner = (*updatable)(nil)
	_ ChosenActioner = (*deletable)(nil)
	_ ChosenActioner = (*saveableUpdatable)(nil)
	_ ChosenActioner = (*saveableDeletable)(nil)
	_ ChosenActioner = (*updatableDeletable)(nil)
	_ ChosenActioner = (*crudPresenter)(nil)

	_ ManualOrderer = (*core)(nil)
)
