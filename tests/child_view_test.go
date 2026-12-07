package tests

import (
	"testing"

	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

// noteRow is a child of MockRecord: parent_id holds the parent's id (model.Field.ShownInParentForm).
type noteRow struct{ ID, ParentID, Text string }

func (n *noteRow) ModelName() string { return "note" }
func (n *noteRow) IsNil() bool       { return n == nil }
func (n *noteRow) Schema() []model.Field {
	return []model.Field{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "parent_id", Type: model.Text(), ShownInParentForm: true},
		{Name: "text", Type: model.Text(), Item: model.ItemLabel},
	}
}
func (n *noteRow) Pointers() []any  { return []any{&n.ID, &n.ParentID, &n.Text} }
func (n *noteRow) Item() model.Item { return model.Item{ID: n.ID, Label: n.Text} }
func (n *noteRow) EncodeFields(w model.FieldWriter) {
	w.String("id", n.ID)
	w.String("parent_id", n.ParentID)
	w.String("text", n.Text)
}
func (n *noteRow) DecodeFields(r model.FieldReader) {}

type noteList []*noteRow

func (l *noteList) Allow() model.Action            { return model.Read | model.Create | model.Delete }
func (l *noteList) IsNil() bool                    { return l == nil }
func (l *noteList) Len() int                       { return len(*l) }
func (l *noteList) At(i int) model.Fielder         { return (*l)[i] }
func (l *noteList) Append() model.Fielder          { n := &noteRow{}; *l = append(*l, n); return n }
func (l *noteList) EncodeFields(model.FieldWriter) {}
func (l *noteList) DecodeFields(model.FieldReader) {}

var noteChild = model.Child{Definition: &model.Definition{Name: "note"}, ParentField: "parent_id", NewList: func() model.TableSlice { return &noteList{} }}

// readCaller keeps the filter of every read of notes and answers the parents with one row ("1").
type readCaller struct {
	recordCaller
	noteFilters []string
}

func (c *readCaller) Call(op router.Operation, args model.Encodable, into model.Decodable, done func(err error)) {
	if op.Entity == "note" {
		if a, ok := args.(*crud.ReadArgs); ok {
			c.noteFilters = append(c.noteFilters, a.Filter.(*noteRow).ParentID)
		}
		done(nil)
		return
	}
	c.recordCaller.Call(op, args, into, done)
}

// The child presenter reads, in the parent's module, only the rows of the selected parent, and a new child row starts
// with that parent's id: the screen never sets the foreign key by hand.
func TestChildView_ListsTheRowsOfTheSelectedParent(t *testing.T) {
	caller := &readCaller{}
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "m"}, newMockList)
	parent := view.New(lister, &conformance.MockRecord{}, view.WithTitle("t"))
	parent.Reload(nil)
	parent.Select("1")

	child := parent.(view.ChildViews).ChildView(noteChild)
	child.Reload(nil)

	if len(caller.noteFilters) != 1 || caller.noteFilters[0] != "1" {
		t.Fatalf("the notes read must be those of parent 1, got filters %v", caller.noteFilters)
	}
	if got := child.NewRecord().(*noteRow).ParentID; got != "1" {
		t.Fatalf("a new note starts with the parent's id, got %q", got)
	}
	parent.Deselect()
	if got := child.NewRecord().(*noteRow).ParentID; got != "" {
		t.Fatalf("with no parent selected a new note has no parent, got %q", got)
	}
}
