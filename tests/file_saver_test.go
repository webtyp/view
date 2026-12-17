package tests

import (
	"testing"

	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/view/conformance"
)

// fileCaller is a transport that uploads files: it records the operation, the fields and the file of SendFile.
type fileCaller struct {
	recordCaller
	op     router.Operation
	fields model.Encodable
	file   []byte
}

func (c *fileCaller) SendFile(op router.Operation, fields model.Encodable, file []byte, into model.Decodable, done func(err error)) {
	c.op, c.fields, c.file = op, fields, file
	done(nil)
}

var _ router.FileSender = (*fileCaller)(nil)

// A presenter that saves also creates a record with its file, through the create operation of its entity: the
// record's fields and the raw file reach the transport's router.FileSender.
func TestFileSaver_SendsTheRecordAndItsFileAsACreate(t *testing.T) {
	caller := &fileCaller{}
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "m"}, newMockList)
	p := view.New(lister, &conformance.MockRecord{}, view.WithTitle("t"))

	fs, ok := p.(view.FileSaver)
	if !ok {
		t.Fatal("a presenter that saves must offer view.FileSaver")
	}
	var err error
	fs.SaveFile(&conformance.MockRecord{ID: "editing", Name: "Knee"}, []byte("%PDF-1.7"), func(e error) { err = e })
	if err != nil {
		t.Fatalf("SaveFile: %v", err)
	}
	want := router.Operation{Module: "m", Entity: (&conformance.MockRecord{}).ModelName(), Action: model.Create}
	if caller.op != want {
		t.Errorf("the file goes by the entity's create, got %v", caller.op)
	}
	if string(caller.file) != "%PDF-1.7" {
		t.Errorf("the raw file must reach SendFile, got %q", caller.file)
	}
	if !conformance.Has(conformance.Payload(caller.fields), "name", "Knee") {
		t.Errorf("the record's fields must go with the file, got %v", conformance.Payload(caller.fields))
	}
	if conformance.Has(conformance.Payload(caller.fields), "id", "editing") {
		t.Errorf("each file is a new record: the key of the record being edited must not be sent, got %v", conformance.Payload(caller.fields))
	}
}

// A transport without router.FileSender is seen: SaveFile answers ErrNoFileUpload and nothing is sent.
func TestFileSaver_TransportWithoutFileUploadIsSeen(t *testing.T) {
	caller := &recordCaller{}
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "m"}, newMockList)
	p := view.New(lister, &conformance.MockRecord{}, view.WithTitle("t"))

	var err error
	p.(view.FileSaver).SaveFile(&conformance.MockRecord{Name: "Knee"}, []byte("%PDF-1.7"), func(e error) { err = e })
	if err != view.ErrNoFileUpload {
		t.Fatalf("SaveFile over a transport without files must answer ErrNoFileUpload, got %v", err)
	}
	if len(caller.calls) != 0 {
		t.Errorf("nothing must be sent, got %v", caller.calls)
	}
}

// fetchCaller is a transport that downloads files: it keeps the operation and id asked for and answers a PDF.
type fetchCaller struct {
	recordCaller
	op router.Operation
	id string
}

func (c *fetchCaller) FetchFile(op router.Operation, id string, done func(file []byte, mime string, err error)) {
	c.op, c.id = op, id
	done([]byte("%PDF-1.7"), "application/pdf", nil)
}

// A presenter reads the file of one of its records through the entity's file operation, and a transport that cannot
// download answers ErrNoFileDownload.
func TestFileReader_ReadsTheFileOfARecord(t *testing.T) {
	caller := &fetchCaller{}
	lister := view.NewCallerLister(view.NewRecords().Caller(caller), view.Ops{Module: "m"}, newMockList)
	p := view.New(lister, &conformance.MockRecord{}, view.WithTitle("t"))

	var file []byte
	var mime string
	p.(view.FileReader).ReadFile("r7", func(f []byte, m string, err error) {
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		file, mime = f, m
	})
	want := router.Operation{Module: "m", Entity: (&conformance.MockRecord{}).ModelName() + crud.FileOperationSuffix, Action: model.Read}
	if caller.op != want || caller.id != "r7" {
		t.Errorf("the file comes from the entity's file operation for r7, got %v %q", caller.op, caller.id)
	}
	if string(file) != "%PDF-1.7" || mime != "application/pdf" {
		t.Errorf("got %q %q", file, mime)
	}

	plain := view.New(view.NewCallerLister(view.NewRecords().Caller(&recordCaller{}), view.Ops{Module: "m"}, newMockList), &conformance.MockRecord{})
	var err error
	plain.(view.FileReader).ReadFile("r7", func(_ []byte, _ string, e error) { err = e })
	if err != view.ErrNoFileDownload {
		t.Fatalf("a transport without downloads answers ErrNoFileDownload, got %v", err)
	}
}

// A screen that wraps the page's shared Caller in Records of its own (records.Caller(d.Caller)) still uploads: the
// layers never stack, so the transport's router.FileSender stays one layer down.
func TestFileSaver_UploadsThroughRecordsWrappedTwice(t *testing.T) {
	caller := &fileCaller{}
	shared := view.NewRecords().Caller(caller)
	lister := view.NewCallerLister(view.NewRecords().Caller(shared), view.Ops{Module: "m"}, newMockList)
	p := view.New(lister, &conformance.MockRecord{}, view.WithTitle("t"))

	var err error
	p.(view.FileSaver).SaveFile(&conformance.MockRecord{Name: "Logo"}, []byte("%PDF-1.7"), func(e error) { err = e })
	if err != nil {
		t.Fatalf("SaveFile through two Records layers: %v", err)
	}
	if string(caller.file) != "%PDF-1.7" {
		t.Fatalf("the file must reach the transport, got %q", caller.file)
	}
}
