package tests

import (
	"testing"

	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

// step is a record people put in order: a section of a page, a room of a floor.
type step struct {
	conformance.MockRecord
	Position int64
}

func (s *step) IsNil() bool { return s == nil }
func (s *step) Schema() []model.Field {
	return append(s.MockRecord.Schema(), model.Field{Name: "position", Type: model.Int()})
}
func (s *step) Pointers() []any { return append(s.MockRecord.Pointers(), &s.Position) }

// stepServer keeps the places it is told, as the server does, and records which rows it was asked to write.
type stepServer struct {
	rows    []view.Record
	records *view.Records
	written []string
	failAt  string // the id whose update fails
}

func (l *stepServer) Records() *view.Records { return l.records }
func (l *stepServer) Page() view.Page        { return view.Page{First: view.All} }
func (l *stepServer) List(_ crud.ReadArgs, done func([]view.Record, error)) {
	done(append([]view.Record(nil), l.rows...), nil)
}

func (l *stepServer) Save(recs []model.Model, done func(error)) {
	for _, r := range recs {
		row := r.(*step)
		l.rows = append(l.rows, row)
		l.records.Put(row)
	}
	done(nil)
}

func (l *stepServer) Update(ids []string, rec model.Model, fields []string, done func(error)) {
	if len(fields) != 1 || fields[0] != "position" {
		done(fmt.Errf("wrote %v, want only position", fields))
		return
	}
	if ids[0] == l.failAt {
		done(fmt.Err("the connection was lost"))
		return
	}
	for _, r := range l.rows {
		if row := r.(*step); row.ID == ids[0] {
			row.Position = rec.(*step).Position
			l.written = append(l.written, row.ID)
			l.records.Put(row)
		}
	}
	done(nil)
}

func newStep(id string, position int64) *step {
	return &step{MockRecord: conformance.MockRecord{ID: id, Name: id}, Position: position}
}

func orderedSteps(rows ...view.Record) (*stepServer, view.Presenter) {
	l := &stepServer{rows: rows, records: view.NewRecords()}
	p := view.New(l, &step{}, view.WithManualOrder("position"))
	p.Reload(nil)
	return l, p
}

func wantOrder(t *testing.T, p view.Presenter, want ...string) {
	t.Helper()
	if got := ids(p.Items()); fmt.Sprintf("%v", got) != fmt.Sprintf("%v", want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestManualOrder_ListFollowsThePlacesAndMoveSavesOnlyWhatChanged(t *testing.T) {
	l, p := orderedSteps(newStep("c", 3), newStep("a", 1), newStep("d", 4), newStep("b", 2))
	wantOrder(t, p, "a", "b", "c", "d")

	m := p.(view.ManualOrderer)
	if place, of := m.Place("c"); place != 3 || of != 4 {
		t.Fatalf("Place(c) = %d of %d, want 3 of 4", place, of)
	}
	var err error
	m.Move("c", 2, func(e error) { err = e })
	if err != nil {
		t.Fatal(err)
	}
	wantOrder(t, p, "a", "c", "b", "d")
	if len(l.written) != 2 {
		t.Fatalf("wrote %v: moving one place changes two records, the others stay untouched", l.written)
	}
	p.Reload(nil)
	wantOrder(t, p, "a", "c", "b", "d")

	m.Move("a", 99, nil) // past the end is the end
	wantOrder(t, p, "c", "b", "d", "a")
}

// Rows from before the order existed all hold the same place: the first move gives each its own.
func TestManualOrder_RepeatedPlacesAreRepairedByTheFirstMove(t *testing.T) {
	_, p := orderedSteps(newStep("a", 0), newStep("b", 0), newStep("c", 0))
	p.(view.ManualOrderer).Move("c", 1, nil)
	wantOrder(t, p, "c", "a", "b")
}

func TestManualOrder_ANewRecordGoesLast(t *testing.T) {
	_, p := orderedSteps(newStep("a", 1), newStep("b", 7))
	p.(view.Saver).Save([]model.Model{newStep("new", 0)}, func(error) {})
	wantOrder(t, p, "a", "b", "new")
}

func TestManualOrder_AFailedMoveIsToldAndLeavesNoStrayPlace(t *testing.T) {
	l, p := orderedSteps(newStep("a", 1), newStep("b", 2))
	l.failAt = "b"
	var err error
	p.(view.ManualOrderer).Move("b", 1, func(e error) { err = e })
	if err == nil {
		t.Fatal("the lost connection must reach the caller")
	}
	if got := p.Record().(*step).Position; got != 0 {
		t.Fatalf("the presenter's own record kept place %d: a new draft would start with it", got)
	}
}

func TestManualOrder_NoPlaceWithoutIt(t *testing.T) {
	p := view.New(&conformance.FakeLister{Rows: []view.Record{&conformance.MockRecord{ID: "1"}}}, &conformance.MockRecord{})
	p.Reload(nil)
	if place, of := p.(view.ManualOrderer).Place("1"); place != 0 || of != 0 {
		t.Fatalf("Place = %d of %d on a list nobody orders by hand", place, of)
	}
}

func TestManualOrder_AWrongDeclarationFailsAtOnce(t *testing.T) {
	assertPanic(t, "view: WithManualOrder: field must be a whole-number (int64) field of the record", func() {
		view.New(&conformance.FakeLister{}, &conformance.MockRecord{}, view.WithManualOrder("name"))
	})
}
