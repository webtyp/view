package tests

import (
	"testing"

	"webtyp.com/json"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

type createReturningCaller struct{}

func (c *createReturningCaller) Call(op router.Operation, args model.Encodable, into model.Decodable, done func(err error)) {
	if op.Action == model.Create && into != nil {
		if err := json.Decode([]byte(`{"id":"p1","name":"María Paz González"}`), into); err != nil {
			if done != nil {
				done(err)
			}
			return
		}
	}
	if done != nil {
		done(nil)
	}
}

func (c *createReturningCaller) Dispatch(op router.Operation, args model.Encodable) {}

func TestSearchFirst_SaveAppearsInItems(t *testing.T) {
	b := view.NewCallerLister(view.NewRecords().Caller(&createReturningCaller{}),
		view.Ops{Module: "m", Page: view.Page{First: 0, Size: 20, More: true}}, newMockList)
	p := view.New(b, &searchFirstRecord{})
	p.Reload(nil)

	var saveErr error
	p.(view.Saver).Save([]model.Model{&searchFirstRecord{MockRecord: conformance.MockRecord{Name: "María Paz González"}}}, func(err error) {
		saveErr = err
	})
	if saveErr != nil {
		t.Fatalf("Save: %v", saveErr)
	}
	items := p.Items()
	if len(items) != 1 || items[0].Label != "María Paz González" {
		t.Fatalf("Items() = %+v, want 1 item with Label %q", items, "María Paz González")
	}
}
