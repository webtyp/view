package view

import "webtyp.com/model"

// ChildViews is implemented by every Presenter built over NewCallerLister: it gives the presenter of a child table
// (model.Child, from the record's generated Children()) whose rows belong to the selected record. A renderer draws
// those rows inside the parent's form.
//
//	if cv, ok := p.(view.ChildViews); ok { attachments := cv.ChildView(children[0]) }
type ChildViews interface {
	// ChildView lists the child rows whose ParentField holds the parent's selected id; a new child row starts with
	// that id. Read it only while a parent record is selected: with none, the filter asks for an empty parent.
	ChildView(c model.Child) Presenter
}

// childLister is the lister a child view is built over: the same caller and module as the parent's.
type childLister interface {
	childLister(newList func() model.TableSlice) Lister
}

func (b *callerLister) childLister(newList func() model.TableSlice) Lister {
	return NewCallerLister(b.caller, Ops{Module: b.ops.Module, Page: Page{First: All}}, newList)
}

// ChildView implements ChildViews.
func (p *core) ChildView(c model.Child) Presenter {
	cl, ok := p.lister.(childLister)
	if !ok {
		panic("view: ChildView: the parent presenter must be built over NewCallerLister")
	}
	ofParent := func() Record {
		rec := c.NewList().Append().(Record)
		setField(rec, c.ParentField, p.Selected())
		return rec
	}
	return New(cl.childLister(c.NewList), ofParent(),
		WithFilter(func() model.Model { return ofParent() }),
		WithNewRecord(ofParent))
}

// setField writes value into the text field named name; a name the schema lacks is a generator defect and panics.
func setField(rec model.Model, name, value string) {
	for i, f := range rec.Schema() {
		if f.Name == name {
			*rec.Pointers()[i].(*string) = value
			return
		}
	}
	panic("view: ChildView: " + rec.ModelName() + " has no field " + name)
}
