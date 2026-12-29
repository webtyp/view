package view

import (
	"webtyp.com/fmt"
	"webtyp.com/lang"
	"webtyp.com/model"
)

// Record is a record a list can show: a model whose Item() ormc generates from the
// fields marked Item:… (model.ItemLabel, …). A model without marks has no Item()
// and cannot be listed — the compiler says so.
type Record interface {
	model.Model
	model.Itemizer
}

// Presenter is the UI-agnostic core behind any CRUD view: list, select, reload.
// Always present. Save/Delete are separate capabilities (see Saver/Deleter).
type Presenter interface {
	Title() string
	SearchPlaceholder() lang.Text

	// Description is what this view is for, shown when no record is selected. "" when WithDescription was not used.
	Description() lang.Text

	// EmptyMessage is what to show, and what to do, when Items() is empty. "" when WithEmpty was not used.
	EmptyMessage() lang.Text

	// FieldOptions are the choices an app gave to select, radio or datalist fields of
	// the record (view.WithOptions); nil when none. The renderer applies them when it builds the form.
	FieldOptions() []FieldChoices
	Record() Record

	// NewRecord is the record a NEW draft starts from (view.WithNewRecord), e.g. with a default document type;
	// nil when WithNewRecord was not used (the form starts empty).
	NewRecord() Record

	Items() []model.Item // the listed rows of this presenter's model (plus those saved since), in List order

	// Reload loads what the list shows on open (the Lister's Page.First: 0 = nothing until a search, All = every
	// row up to MaxPage) and clears any search. The result is asynchronous: done runs once, after List delivers,
	// and the renderer paints Items() from inside it. done is always safe to call even if the caller passes nil.
	Reload(done func(error))

	// Search asks the server for the rows matching term, Page.Size at a time ("" = back to Reload). The search runs
	// on the server: with pages the browser never holds every row.
	Search(term string, done func(error))

	// HasMore reports whether scrolling to the end may bring more rows for the current search; More brings them.
	HasMore() bool
	More(done func(error))

	Selected() string        // currently selected id ("" if none)
	Select(id string) Record // marks id and returns its record from the internal index; unknown id → nil, selection unchanged
	Deselect()               // clears the selection

	// OnChange registers fn to run after any record of this presenter's model
	// changes in the shared Records (a save from any screen, a sync). A renderer
	// re-reads Items() inside fn.
	OnChange(fn func())
}

// Fetcher brings one record by its id from the server into the shared copy, so Select finds it even when no list
// or search holds it: a form opened for that record from another screen (BrowserDeps.OpenRecord). An id the caller
// may not see, or that does not exist, ends in ErrRecordNotFound. Every presenter view.New returns has it.
//
//	if f, ok := presenter.(view.Fetcher); ok { f.Fetch(id, func(err error) { rec := presenter.Select(id) }) }
type Fetcher interface {
	Fetch(id string, done func(error))
}

// Saver creates NEW records (a create operation): a record that already exists
// is changed with Updater, never saved again — its id is written only by the
// server, so a Save with an id is refused ("field written only by the server").
// A slice, not a single record: the one-record case is a slice of one, so there
// is exactly one write path to implement, test and reason about. This is what
// the "+" new-record flow uses; editing a loaded record goes through Updater.
//
// The outcome arrives asynchronously through done, which is always non-nil:
// Save never blocks and returns no error. Every failure — including the
// programming errors view validates before reaching the lister — travels
// through done, so there is exactly one way to report the result.
//
// Implemented by a Lister to declare the capability, and re-exposed by the
// Presenter view.New returns when the backend has it.
//
// On success a single record sent to Save carries what the server stored (its id included): a form that created it
// keeps editing that record.
type Saver interface {
	Save(recs []model.Model, done func(error))
}

// FileSaver creates one record that carries a file: rec holds the record's other fields and file the raw bytes of
// its file field (an input.FileKind), already checked in the browser with the field's ValidateFile. One file, one
// new record (ARCHITECTURE D46): rec's key is not sent, the server gives each row its id. Every presenter that saves offers it; a transport that does not upload files
// (router.FileSender) answers ErrNoFileUpload.
//
//	if fs, ok := presenter.(view.FileSaver); ok { fs.SaveFile(rec, photo, done) }
type FileSaver interface {
	SaveFile(rec model.Model, file []byte, done func(error))
}

type fileUploadError string

func (e fileUploadError) Error() string { return lang.Translate(string(e)).String() }

// ErrNoFileUpload is what SaveFile answers when the connection to the server cannot carry a file.
const ErrNoFileUpload fileUploadError = "This connection does not upload files"

// FileReader reads the file of one record of the presenter's entity (its file field), through the transport's
// router.FileFetcher: the bytes and their type. Every presenter built over NewCallerLister has it; a transport that
// cannot download answers ErrNoFileDownload.
//
//	presenter.(view.FileReader).ReadFile(item.ID, func(file []byte, mime string, err error) { … })
type FileReader interface {
	ReadFile(id string, done func(file []byte, mime string, err error))
}

// ErrRecordNotFound is what Fetch answers when the record does not exist or the signed-in person may not see it.
const ErrRecordNotFound recordError = "That record was not found"

type recordError string

func (e recordError) Error() string { return lang.Translate(string(e)).String() }

// ErrNoFileDownload is what ReadFile answers when the connection to the server cannot bring a file.
const ErrNoFileDownload fileUploadError = "Files cannot be opened over this connection"

// Updater patches ONLY the named columns across every id, in a single
// statement. It is deliberately NOT Save with a partial record: sending whole
// records to change one column reverts, in silence, every other column that
// someone else changed since this client last reloaded — the classic lost
// update. Naming the columns makes that impossible: what is not in fields is
// never written.
//
// rec carries the values (it is the form's own record, already validated);
// fields names the columns to write. Values stay inside the generated typed
// struct — no name→value bag, no `any`, no reflection.
//
// fields holds Schema() field names and pairs directly with
// form.DirtyFields(). An empty fields slice is an error, not a no-op.
//
// The outcome arrives asynchronously through done, which is always non-nil:
// Update never blocks and returns no error. Every failure travels through
// done, so there is exactly one way to report the result.
//
// Implemented by a Lister to declare the capability, and re-exposed by the
// Presenter view.New returns when the backend has it.
type Updater interface {
	Update(ids []string, rec model.Model, fields []string, done func(error))
}

// Deleter removes records. A slice for the same reason as Saver: the
// one-record case is a slice of one.
//
// The outcome arrives asynchronously through done, which is always non-nil:
// Delete never blocks and returns no error. Every failure travels through
// done, so there is exactly one way to report the result.
//
// Implemented by a Lister to declare the capability, and re-exposed by the
// Presenter view.New returns when the backend has it.
type Deleter interface {
	Delete(ids []string, done func(error))
}

// FieldChoices are the choices of one field, decided by the app and not by the
// module: the countries first in a list, say.
type FieldChoices struct {
	Field   string // the field's schema name, e.g. "document_country"
	Options []fmt.KeyValue
}

type config struct {
	newRecord         func() Record
	fieldOptions      []FieldChoices
	title             string
	searchPlaceholder lang.Text
	description       lang.Text
	emptyMessage      lang.Text
	filter            func() model.Model
	peopleDoNotCreate bool
	chosenButtons     []ChosenButton
	orderField        string
	item              func(Record) model.Item
}

// Option is a functional configuration option for New.
type Option func(*config)

// WithTitle sets the title of the view.
func WithTitle(title string) Option {
	return func(c *config) {
		c.title = title
	}
}

// WithSearchPlaceholder sets the search placeholder of the view.
func WithSearchPlaceholder(placeholder lang.Text) Option {
	return func(c *config) {
		c.searchPlaceholder = placeholder
	}
}

// WithDescription sets what this view is for, shown when no record is selected.
func WithDescription(d lang.Text) Option {
	return func(c *config) { c.description = d }
}

// WithNewRecord sets the record a NEW draft starts from: fn returns a fresh one on every call.
func WithNewRecord(fn func() Record) Option {
	return func(c *config) { c.newRecord = fn }
}

// WithOptions gives the choices of a select, radio group or datalist field of
// the record. The module declares the field; the app decides its choices.
func WithOptions(field string, opts ...fmt.KeyValue) Option {
	return func(c *config) { c.fieldOptions = append(c.fieldOptions, FieldChoices{Field: field, Options: opts}) }
}

// WithFilter narrows every read of the list to what filter returns at that moment (crud.ReadArgs.Filter, applied by
// the entity's Search rule). Change what it returns and call Reload: the list then shows only the new rows, never
// the ones the previous filter listed.
//
//	view.WithFilter(func() model.Model { return &MedicalHistory{PatientId: chosen.PatientId} })
func WithFilter(filter func() model.Model) Option {
	return func(c *config) { c.filter = filter }
}

// WithItem decides how a record shows in the list, for what its field marks (model.ItemLabel…) cannot say, such as the
// name of a state. Start from rec.Item() and keep its ID.
//
//	view.WithItem(func(rec view.Record) model.Item {
//		it := rec.Item()
//		it.Description = stateName(rec.(*Order))
//		return it
//	})
func WithItem(item func(rec Record) model.Item) Option {
	return func(c *config) { c.item = item }
}

// WithEmpty sets what to show, and what to do, when the list has no records yet.
func WithEmpty(msg lang.Text) Option {
	return func(c *config) { c.emptyMessage = msg }
}

// PeopleDoNotCreate declares that people do not create new records on this screen, even when the entity allows
// Create on the server (e.g. records created by another module or by the system): the returned Presenter is not a
// Saver, so the screen offers no "+" button.
func PeopleDoNotCreate() Option {
	return func(c *config) { c.peopleDoNotCreate = true }
}

// WithButtonForChosen adds one or more buttons shown below the chosen record in its detail panel.
func WithButtonForChosen(buttons ...ChosenButton) Option {
	return func(c *config) { c.chosenButtons = append(c.chosenButtons, buttons...) }
}

// New builds the presenter over a Lister. Mandatory collaborators are
// positional; a nil/empty mandatory value panics — a loud development
// diagnostic.
//
// The Presenter's capabilities MIRROR the lister's: it is a Saver iff l
// implements Saver, and so on. There is no configuration that can claim
// a capability the lister does not have.
func New(
	l Lister,
	record Record,
	opts ...Option,
) Presenter {
	if l == nil {
		panic("view: New: lister is required")
	}
	if model.IsNil(record) {
		panic("view: New: record is required")
	}
	if l.Records() == nil {
		panic("view: New: the lister's Records is required — give it its own view.NewRecords()")
	}
	if sf, ok := record.(model.SearchFirst); ok && sf.ListsOnlyAfterSearch() && l.Page().declared().First != 0 {
		panic("view: New: the record lists only after a search; its Page.First must be 0")
	}

	cfg := &config{}
	for _, opt := range opts {
		opt(cfg)
	}
	for _, btn := range cfg.chosenButtons {
		if !btn.Operation.Valid() {
			panic("view: WithButtonForChosen: ChosenButton.Operation must be a valid router.Operation")
		}
		if btn.Label == "" {
			panic("view: WithButtonForChosen: ChosenButton.Label is required")
		}
	}

	c := &core{
		lister:            l,
		record:            record,
		title:             cfg.title,
		searchPlaceholder: cfg.searchPlaceholder,
		description:       cfg.description,
		emptyMessage:      cfg.emptyMessage,
		fieldOptions:      cfg.fieldOptions,
		newRecord:         cfg.newRecord,
		filter:            cfg.filter,
		chosenButtons:     cfg.chosenButtons,
		orderField:        cfg.orderField,
		item:              cfg.item,
	}
	if cfg.orderField != "" {
		c.orderAt = orderIndex(record, cfg.orderField)
	}

	_, hasS := l.(Saver)
	_, hasU := l.(Updater)
	_, hasD := l.(Deleter)
	if cfg.orderField != "" && !hasU {
		panic("view: WithManualOrder: the lister must be an Updater, moving a record saves its place")
	}
	if cfg.peopleDoNotCreate {
		hasS = false
	}

	switch {
	case hasS && hasU && hasD:
		return &crudPresenter{core: c}
	case hasS && hasU:
		return &saveableUpdatable{core: c}
	case hasS && hasD:
		return &saveableDeletable{core: c}
	case hasU && hasD:
		return &updatableDeletable{core: c}
	case hasS:
		return &saveable{core: c}
	case hasU:
		return &updatable{core: c}
	case hasD:
		return &deletable{core: c}
	default:
		return c
	}
}
