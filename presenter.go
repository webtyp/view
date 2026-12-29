package view

import (
	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/router"
)

var (
	opSavePrefix         = "view: Save"
	opUpdatePrefix       = "view: Update"
	opDeletePrefix       = "view: Delete"
	opRunForChosenPrefix = "view: RunForChosen"
	identLister          = "lister"
	identID              = "id"
)

type core struct {
	lister            Lister
	record            Record
	title             string
	searchPlaceholder lang.Text
	description       lang.Text
	emptyMessage      lang.Text
	fieldOptions      []FieldChoices
	newRecord         func() Record
	filter            func() model.Model // WithFilter; nil = every row the lister reads
	chosenButtons     []ChosenButton
	orderField        string // WithManualOrder; "" = the order the lister answers
	item              func(Record) model.Item // WithItem; nil = the record's own Item
	orderAt           int    // its index in the schema

	order    []string // ids of the listed rows, in List order; ids put later go first
	selected string
	term     string   // the search the listed rows answer ("" = none)
	more     bool     // the last page was full: the server may have more rows for term
	known    []string // ids an earlier load listed: never shown again as freshly saved (another filter's rows)
}

func (p *core) Title() string {
	return p.title
}

func (p *core) SearchPlaceholder() lang.Text {
	return p.searchPlaceholder
}

func (p *core) Description() lang.Text {
	return p.description
}

func (p *core) EmptyMessage() lang.Text {
	return p.emptyMessage
}

func (p *core) FieldOptions() []FieldChoices {
	return p.fieldOptions
}

func (p *core) NewRecord() Record {
	if p.newRecord == nil {
		return nil
	}
	return p.newRecord()
}

func (p *core) Record() Record {
	return p.record
}

// Items: the rows of this model in the shared copy — those this presenter never
// listed (saved here or elsewhere, synced) first, then the listed ones in List order.
// When a search is active, only the rows matching the search (listed ones) are returned. WithManualOrder puts them all
// in the order people gave them instead.
func (p *core) Items() []model.Item {
	rows := p.rows()
	if len(rows) == 0 {
		return nil
	}
	items := make([]model.Item, len(rows))
	for i := range rows {
		items[i] = rows[i].item
		if p.item != nil {
			items[i] = p.item(rows[i].rec)
		}
	}
	return items
}

// rows is what Items shows, with each record.
func (p *core) rows() []recordEntry {
	entries := p.lister.Records().items(p.record.ModelName())
	var rows []recordEntry
	if p.term == "" {
		for _, e := range entries {
			if !containsID(p.order, e.item.ID) && !containsID(p.known, e.item.ID) {
				rows = append(rows, e)
			}
		}
	}
	for _, id := range p.order {
		for _, e := range entries {
			if e.item.ID == id {
				rows = append(rows, e)
				break
			}
		}
	}
	if p.OrderedByHand() {
		p.sortByHand(rows)
	}
	return rows
}

func (p *core) OnChange(fn func()) { p.lister.Records().OnChange(p.record.ModelName(), fn) }

func (p *core) Selected() string {
	return p.selected
}

// Reload loads what the list shows on open (Page.First): nothing when First is 0 (the screen waits for a search),
// every row up to MaxPage when First is All. It clears any search.
func (p *core) Reload(done func(error)) {
	if done == nil {
		done = func(error) {}
	}
	page := p.lister.Page().declared()
	p.term = ""
	switch page.First {
	case 0:
		p.order, p.more = p.order[:0], false
		done(nil)
	case All:
		p.load(crud.ReadArgs{Limit: crud.MaxPage}, false, false, done)
	default:
		p.load(crud.ReadArgs{Limit: int64(page.First)}, false, page.More, done)
	}
}

// Search asks the server for the rows matching term, one Page.Size at a time; "" goes back to what Reload shows.
func (p *core) Search(term string, done func(error)) {
	if done == nil {
		done = func(error) {}
	}
	if term == "" {
		p.Reload(done)
		return
	}
	page := p.lister.Page().declared()
	p.term = term
	p.load(crud.ReadArgs{Search: term, Limit: int64(page.Size)}, false, page.More, done)
}

// HasMore reports whether the last page was full, so scrolling to the end may bring more rows.
func (p *core) HasMore() bool { return p.more }

// More asks for the rows after the last one shown, for the same search. With nothing more it does nothing.
func (p *core) More(done func(error)) {
	if done == nil {
		done = func(error) {}
	}
	if !p.more || len(p.order) == 0 {
		done(nil)
		return
	}
	page := p.lister.Page().declared()
	p.load(crud.ReadArgs{Search: p.term, After: p.order[len(p.order)-1], Limit: int64(page.Size)}, true, page.More, done)
}

// load calls List and records its rows: replacing the listed ones, or after them when appending.
func (p *core) load(args crud.ReadArgs, appending, paged bool, done func(error)) {
	if p.filter != nil {
		args.Filter = p.filter()
	}
	p.lister.List(args, func(rows []Record, err error) {
		if err != nil {
			done(err)
			return
		}
		if !appending {
			if p.filter != nil {
				for _, id := range p.order {
					if !containsID(p.known, id) {
						p.known = append(p.known, id)
					}
				}
			}
			p.order = p.order[:0]
		}
		for _, row := range rows {
			p.order = append(p.order, row.Item().ID)
		}
		p.more = paged && int64(len(rows)) == args.Limit
		p.lister.Records().Put(rows...)
		done(nil)
	})
}

// Fetch reads the record id (crud.ReadArgs.ID) and puts it in the shared copy without changing what the list shows.
func (p *core) Fetch(id string, done func(error)) {
	if done == nil {
		done = func(error) {}
	}
	if id == "" {
		done(ErrRecordNotFound)
		return
	}
	p.lister.List(crud.ReadArgs{ID: id, Limit: 1}, func(rows []Record, err error) {
		if err != nil {
			done(err)
			return
		}
		for _, row := range rows {
			if row.Item().ID == id {
				p.lister.Records().Put(row)
				done(nil)
				return
			}
		}
		done(ErrRecordNotFound)
	})
}

func (c *core) lookup(id string) (Record, bool) {
	return c.lister.Records().Get(c.record.ModelName(), id)
}

func (p *core) Select(id string) Record {
	m, ok := p.lookup(id)
	if !ok {
		return nil
	}
	p.selected = id
	return m
}

func (p *core) Deselect() {
	p.selected = ""
}

func (c *core) save(recs []model.Model, done func(error)) {
	if done == nil {
		done = func(error) {}
	}
	if len(recs) == 0 {
		done(fmt.Err(opSavePrefix, "requires at least one", "record"))
		return
	}
	for _, rec := range recs {
		if model.IsNil(rec) {
			done(fmt.Err(opSavePrefix, "payload", "is nil"))
			return
		}
	}

	b, ok := c.lister.(Saver)
	if !ok {
		done(fmt.Err(opSavePrefix, ":", identLister, "does not implement", typeName("view.Saver")))
		return
	}
	c.placeLast(recs)
	b.Save(recs, done)
}

func (c *core) saveFile(rec model.Model, file []byte, done func(error)) {
	if done == nil {
		done = func(error) {}
	}
	if model.IsNil(rec) {
		done(fmt.Err(opSavePrefix, "payload", "is nil"))
		return
	}
	fs, ok := c.lister.(FileSaver)
	if !ok {
		done(ErrNoFileUpload)
		return
	}
	c.placeLast([]model.Model{rec})
	fs.SaveFile(rec, file, done)
}

func (c *core) update(ids []string, rec model.Model, fields []string, done func(error)) {
	if done == nil {
		done = func(error) {}
	}
	if len(ids) == 0 {
		done(fmt.Err(opUpdatePrefix, "requires at least one", identID))
		return
	}
	if len(fields) == 0 {
		done(fmt.Err(opUpdatePrefix, "requires at least one", "field"))
		return
	}
	if model.IsNil(rec) {
		done(fmt.Err(opUpdatePrefix, "record", "is nil"))
		return
	}

	b, ok := c.lister.(Updater)
	if !ok {
		done(fmt.Err(opUpdatePrefix, ":", identLister, "does not implement", typeName("view.Updater")))
		return
	}
	b.Update(ids, rec, fields, done)
}

func (c *core) Actions() []Action {
	if runner, ok := c.lister.(ActionRunner); ok {
		return runner.Actions()
	}
	return nil
}

func (c *core) Run(op router.Operation, done func(error)) {
	if done == nil {
		done = func(error) {}
	}
	runner, ok := c.lister.(ActionRunner)
	if !ok {
		done(errUnknownAction(op))
		return
	}

	actions := runner.Actions()
	var action *Action
	for i := range actions {
		if actions[i].Operation == op {
			action = &actions[i]
			break
		}
	}
	if action == nil {
		done(errUnknownAction(op))
		return
	}

	var args model.Encodable
	if action.Args != nil {
		records := make([]model.Model, 0, len(c.order))
		for _, id := range c.order {
			if rec, ok := c.lookup(id); ok {
				records = append(records, rec)
			}
		}
		args = action.Args(records)
	}

	runner.RunAction(op, args, func(err error) {
		if err != nil {
			done(err)
			return
		}
		c.Reload(done)
	})
}

func (c *core) ChosenButtons() []ChosenButton {
	return c.chosenButtons
}

func (c *core) RunForChosen(op router.Operation, chosen model.Model, done func(error)) {
	if done == nil {
		done = func(error) {}
	}
	var btn *ChosenButton
	for i := range c.chosenButtons {
		if c.chosenButtons[i].Operation == op {
			btn = &c.chosenButtons[i]
			break
		}
	}
	if btn == nil {
		done(errUnknownAction(op))
		return
	}
	if model.IsNil(chosen) {
		done(fmt.Err(opRunForChosenPrefix, "record", "is nil"))
		return
	}
	var args model.Encodable
	if btn.Args != nil {
		args = btn.Args(chosen)
	}
	onDone := func(err error) {
		if err != nil {
			done(err)
			return
		}
		c.Reload(done)
	}
	if caller, ok := c.lister.(interface {
		callOp(op router.Operation, args model.Encodable, done func(error))
	}); ok {
		caller.callOp(op, args, onDone)
		return
	}
	if runner, ok := c.lister.(ActionRunner); ok {
		runner.RunAction(op, args, onDone)
		return
	}
	done(errUnknownAction(op))
}

func (c *core) delete(ids []string, done func(error)) {
	if done == nil {
		done = func(error) {}
	}
	if len(ids) == 0 {
		done(fmt.Err(opDeletePrefix, "requires at least one", identID))
		return
	}
	for _, id := range ids {
		if _, ok := c.lookup(id); !ok {
			done(fmt.Errf("view: Delete: unknown id %q", id))
			return
		}
	}

	b, ok := c.lister.(Deleter)
	if !ok {
		done(fmt.Err(opDeletePrefix, ":", identLister, "does not implement", typeName("view.Deleter")))
		return
	}
	b.Delete(ids, done)
}

// The capability wrappers below follow the pattern documented in lister.go:
// thin structs whose only difference is the method SET. See it before editing.
type saveable struct {
	*core
}

func (s *saveable) SaveFile(rec model.Model, file []byte, done func(error)) {
	s.saveFile(rec, file, done)
}

func (s *saveable) Save(recs []model.Model, done func(error)) {
	s.save(recs, done)
}

type updatable struct {
	*core
}

func (u *updatable) Update(ids []string, rec model.Model, fields []string, done func(error)) {
	u.update(ids, rec, fields, done)
}

type deletable struct {
	*core
}

func (d *deletable) Delete(ids []string, done func(error)) {
	d.delete(ids, done)
}

type saveableUpdatable struct {
	*core
}

func (su *saveableUpdatable) SaveFile(rec model.Model, file []byte, done func(error)) {
	su.saveFile(rec, file, done)
}

func (su *saveableUpdatable) Save(recs []model.Model, done func(error)) {
	su.save(recs, done)
}

func (su *saveableUpdatable) Update(ids []string, rec model.Model, fields []string, done func(error)) {
	su.update(ids, rec, fields, done)
}

type saveableDeletable struct {
	*core
}

func (sd *saveableDeletable) SaveFile(rec model.Model, file []byte, done func(error)) {
	sd.saveFile(rec, file, done)
}

func (sd *saveableDeletable) Save(recs []model.Model, done func(error)) {
	sd.save(recs, done)
}

func (sd *saveableDeletable) Delete(ids []string, done func(error)) {
	sd.delete(ids, done)
}

type updatableDeletable struct {
	*core
}

func (ud *updatableDeletable) Update(ids []string, rec model.Model, fields []string, done func(error)) {
	ud.update(ids, rec, fields, done)
}

func (ud *updatableDeletable) Delete(ids []string, done func(error)) {
	ud.delete(ids, done)
}

type crudPresenter struct {
	*core
}

func (c *crudPresenter) OnChange(fn func()) {
	c.core.OnChange(fn)
}

func (c *crudPresenter) SaveFile(rec model.Model, file []byte, done func(error)) {
	c.saveFile(rec, file, done)
}

func (c *crudPresenter) Save(recs []model.Model, done func(error)) {
	c.save(recs, done)
}

func (c *crudPresenter) Update(ids []string, rec model.Model, fields []string, done func(error)) {
	c.update(ids, rec, fields, done)
}

func (c *crudPresenter) Delete(ids []string, done func(error)) {
	c.delete(ids, done)
}

func typeName(name string) string { return name }

// ReadFile implements FileReader.
func (c *core) ReadFile(id string, done func(file []byte, mime string, err error)) {
	fr, ok := c.lister.(interface {
		readFile(id string, done func(file []byte, mime string, err error))
	})
	if !ok {
		done(nil, "", ErrNoFileDownload)
		return
	}
	fr.readFile(id, done)
}
