package tests

import (
	"testing"

	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

// A remote list sends the search, the last row shown and the page size to its list operation, as the module's Page
// declares: patients open empty, search 20 at a time, and scroll on from the last row.
func TestCallerLister_SendsSearchAndPage(t *testing.T) {
	caller := &recordCaller{}
	b := view.NewCallerLister(view.NewRecords().Caller(caller),
		view.Ops{Module: "m", Page: view.Page{First: 0, Size: 20, More: true}}, newMockList)
	p := view.New(b, &conformance.MockRecord{})

	p.Reload(nil)
	if len(caller.calls) != 0 {
		t.Fatalf("Page.First 0: opening must not call the list operation, got %v", caller.calls)
	}
	p.Search("maria", nil)
	expectedOp := router.Operation{Module: "m", Entity: (&conformance.MockRecord{}).ModelName(), Action: model.Read}
	if len(caller.calls) != 1 || caller.calls[0].op != expectedOp {
		t.Fatalf("Search: want one call to %v, got %v", expectedOp, caller.calls)
	}
	pairs := conformance.Payload(caller.calls[0].args)
	if !conformance.Has(pairs, "search", "maria") || !conformance.Has(pairs, "limit", "20") {
		t.Errorf("Search payload: want search=maria limit=20, got %v", pairs)
	}
}

// searchFirstRecord is conformance.MockRecord declared with ListsOnlyAfterSearch.
type searchFirstRecord struct{ conformance.MockRecord }

func (*searchFirstRecord) ListsOnlyAfterSearch() bool { return true }

func TestNew_SearchFirstNeedsAnEmptyOpening(t *testing.T) {
	defer func() {
		if r := recover(); r != "view: New: the record lists only after a search; its Page.First must be 0" {
			t.Errorf("panic = %v", r)
		}
	}()
	view.New(&conformance.FakeLister{PageSize: view.Page{First: view.All}}, &searchFirstRecord{})
}

func TestNew_SearchFirstWithEmptyOpeningIsAccepted(t *testing.T) {
	view.New(&conformance.FakeLister{PageSize: view.Page{First: 0, Size: 20}}, &searchFirstRecord{})
}

// recordlessLister is a lister that forgot its Records.
type recordlessLister struct{ conformance.FakeLister }

func (*recordlessLister) Records() *view.Records { return nil }

// A lister without Records is refused when the screen is built, not with a nil pointer when it first draws.
func TestNew_ListerWithoutRecordsIsRefused(t *testing.T) {
	defer func() {
		if r := recover(); r != "view: New: the lister's Records is required — give it its own view.NewRecords()" {
			t.Errorf("panic = %v", r)
		}
	}()
	view.New(&recordlessLister{}, &conformance.MockRecord{})
}
