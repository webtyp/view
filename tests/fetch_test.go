package tests

import (
	"errors"
	"testing"

	"webtyp.com/crud"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

// idLister answers only reads by id, as the server does with crud.ReadArgs.ID, and counts them.
type idLister struct {
	rows    []view.Record
	records *view.Records
	reads   []crud.ReadArgs
}

func (l *idLister) Records() *view.Records {
	if l.records == nil {
		l.records = view.NewRecords()
	}
	return l.records
}

func (l *idLister) Page() view.Page { return view.Page{First: 0, Size: 20} }

func (l *idLister) List(args crud.ReadArgs, done func([]view.Record, error)) {
	l.reads = append(l.reads, args)
	var out []view.Record
	for _, r := range l.rows {
		if r.Item().ID == args.ID {
			out = append(out, r)
		}
	}
	done(out, nil)
}

// A form opened for one record from another screen finds it although no list or search brought it.
func TestFetch_BringsTheRecordSoSelectFindsIt(t *testing.T) {
	l := &idLister{rows: []view.Record{&conformance.MockRecord{ID: "p7", Name: "Maria"}}}
	p := view.New(l, &conformance.MockRecord{})
	if p.Select("p7") != nil {
		t.Fatal("before Fetch no list holds p7")
	}
	got := errors.New("done not called")
	p.(view.Fetcher).Fetch("p7", func(err error) { got = err })
	if got != nil {
		t.Fatalf("Fetch: %v", got)
	}
	if len(l.reads) != 1 || l.reads[0].ID != "p7" {
		t.Fatalf("Fetch must read by id once, got %v", l.reads)
	}
	if rec := p.Select("p7"); rec == nil || rec.Item().Label != "Maria" {
		t.Fatalf("after Fetch Select(p7) = %v, want Maria", rec)
	}
}

// A record that does not exist, or that the person may not see, ends in ErrRecordNotFound.
func TestFetch_UnknownRecordIsNotFound(t *testing.T) {
	p := view.New(&idLister{}, &conformance.MockRecord{})
	var got error
	p.(view.Fetcher).Fetch("nobody", func(err error) { got = err })
	if !errors.Is(got, view.ErrRecordNotFound) {
		t.Fatalf("Fetch(nobody) = %v, want ErrRecordNotFound", got)
	}
}
