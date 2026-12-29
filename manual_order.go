package view

import "webtyp.com/model"

const errManualOrderField = "view: WithManualOrder: field must be a whole-number (int64) field of the record"

// ManualOrderer is implemented by EVERY Presenter view.New returns; without WithManualOrder every Place is 0, 0.
type ManualOrderer interface {
	// OrderedByHand says whether people put these records in order (WithManualOrder).
	OrderedByHand() bool
	// Place is where the record is in the list, counting from 1, and how many there are. 0, 0 when it has no place
	// to show: the records are not ordered by hand, or the list shows only some of them (a search, a page).
	Place(id string) (place, of int)
	// Move puts the record at place (1 is the first) and shifts the others, saving only the records whose place
	// changed.
	Move(id string, place int, done func(error))
}

// WithManualOrder lets people put the records in order by hand: the list shows them by field, lower first, the
// layout offers «Move up» and «Move down» on the open record, and a new record goes last. field is a whole number
// the form does not show (model.Int(), no input widget): people move records, they never type a number.
//
//	view.New(lister, &Section{}, view.WithManualOrder(Section_.Position))
func WithManualOrder(field string) Option {
	return func(c *config) { c.orderField = field }
}

// orderIndex is the schema index of field in record, or a panic: a list that cannot be ordered is a wrong declaration.
func orderIndex(record Record, field string) int {
	ptrs := record.Pointers()
	for i, f := range record.Schema() {
		if f.Name == field {
			if _, ok := ptrs[i].(*int64); ok {
				return i
			}
		}
	}
	panic(errManualOrderField)
}

func (c *core) OrderedByHand() bool { return c.orderField != "" }

// orderPointer is where rec keeps its place.
func (c *core) orderPointer(rec model.Model) *int64 {
	p, _ := rec.Pointers()[c.orderAt].(*int64)
	return p
}

// sortByHand orders entries by the order field, ties kept as they came.
func (c *core) sortByHand(entries []recordEntry) {
	for i := 1; i < len(entries); i++ { // insertion sort: no sort dependency in the browser bundle
		cur := entries[i]
		at := *c.orderPointer(cur.rec)
		j := i - 1
		for j >= 0 && *c.orderPointer(entries[j].rec) > at {
			entries[j+1] = entries[j]
			j--
		}
		entries[j+1] = cur
	}
}

// placeLast gives the new records the places after the last one known.
func (c *core) placeLast(recs []model.Model) {
	if !c.OrderedByHand() {
		return
	}
	last := int64(0)
	for _, rec := range c.lister.Records().All(c.record.ModelName()) {
		if at := *c.orderPointer(rec); at > last {
			last = at
		}
	}
	for _, rec := range recs {
		last++
		*c.orderPointer(rec) = last
	}
}

func (c *core) Place(id string) (place, of int) {
	if !c.OrderedByHand() || c.term != "" || c.more {
		return 0, 0
	}
	items := c.Items()
	for i := range items {
		if items[i].ID == id {
			return i + 1, len(items)
		}
	}
	return 0, 0
}

func (c *core) Move(id string, place int, done func(error)) {
	if done == nil {
		done = func(error) {}
	}
	from, of := c.Place(id)
	if from == 0 {
		done(ErrRecordNotFound)
		return
	}
	if place < 1 {
		place = 1
	}
	if place > of {
		place = of
	}
	ids := make([]string, 0, of)
	for _, it := range c.Items() {
		if it.ID != id {
			ids = append(ids, it.ID)
		}
	}
	ids = append(ids, "")
	copy(ids[place:], ids[place-1:])
	ids[place-1] = id
	c.renumber(ids, 0, done)
}

// renumber saves place i+1 on each record of ids from i on, one after the other, skipping those already there.
func (c *core) renumber(ids []string, i int, done func(error)) {
	for ; i < len(ids); i++ {
		rec, ok := c.lookup(ids[i])
		if ok && *c.orderPointer(rec) != int64(i+1) {
			break
		}
	}
	if i == len(ids) {
		done(nil)
		return
	}
	// The presenter's own record carries the one field sent, and is left as it was: a new draft starts from it.
	at := c.orderPointer(c.record)
	before := *at
	*at = int64(i + 1)
	c.update([]string{ids[i]}, c.record, []string{c.orderField}, func(err error) {
		*at = before
		if err != nil {
			done(err)
			return
		}
		c.renumber(ids, i+1, done)
	})
}
