package view

import (
	"webtyp.com/country"
	"webtyp.com/document"
	"webtyp.com/dom"
	"webtyp.com/events"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/time"
)

// RecordResult is the id and display label returned when another module's form saves a record (D7).
type RecordResult struct {
	ID    string
	Label string
}

// BrowserDeps is what every module's screens get in the browser. A new need becomes a field here, never a parameter.
//
//	Screens: func(d view.BrowserDeps) []view.Screen { return ui.Screens(d.Caller, d.Zone) }
type BrowserDeps struct {
	Caller          router.Caller
	Zone            time.Zone
	IDs             model.IDGenerator // makes the ids a screen needs (the browser side of the app's NewIDs)
	Countries       country.Catalog   // the installation's countries: the default and which come first (App.Countries); zero when the app set none
	Use             model.ModuleUse   // how the current user uses the module (D3); zero when not scoped
	LinkedRecordIDs []string          // record IDs linked to the current account for this module (D2)
	// OpenForm opens the creation form of another module (D7) and calls onSaved with the created record's id and label.
	OpenForm func(module string, onSaved func(RecordResult), onCancel func()) dom.Component
	// Notices are the notices the server sends to the signed-in user (sse.UserNotices): a topic with no data, after
	// which the screen reads what changed through Caller. nil when nobody is signed in.
	//
	//	if d.Notices != nil { d.Notices.Subscribe(clinicalencounter.AgendaChanged, func(events.Event) { reload() }) }
	Notices events.Subscriber
	// Can says whether the signed-in person may do action on resource, with the same rule the server applies
	// (User.Can): a screen shows only the actions it allows. nil = nobody signed in: no action that changes data.
	//
	//	crudview.Config{Presenter: p, Can: d.Can}
	Can func(resource model.Resource, action model.Action) bool
	// Documents selects the rendering engine for each printable document requirement declared by a screen
	// via d.Documents.Require(keeps, paper). Built once by appkit/browser from Browser.DocumentEngines.
	Documents *document.Catalog
	// SecondFactor verifies or enrolls a second factor for the active session without naming the mode.
	SecondFactor SecondFactor
	// Device is what only a browser has (appkit/frontend.Device{}); nil in the server, demos and tests.
	Device Device
}

// Device is what only a browser has (appkit/frontend.Device{}); a screen asks it for a capability with a type assertion:
//
//	p, ok := d.Device.(webauthn.PasskeyDevice)
type Device interface {
	WarnOnLeave(pending func() bool) // closing or reloading the page asks first while pending() is true
}

// SecondFactor verifies or enrolls a second factor for the active session without naming the mode (e.g. passkey).
type SecondFactor interface {
	Verify(done func(err error))
	Enroll(invitationCode string, done func(err error))
}

// ModuleBrowser is what a module adds to the browser. Zero on the server.
type ModuleBrowser struct {
	Screens func(d BrowserDeps) []Screen
}

// EntryScreen builds the entry screen of one sign-in mode and hands it to done, with open=false when the mode is not
// open at the door the visit came through (it asks its own route, ARCHITECTURE D78). It answers through done, never by
// waiting: the browser has one thread, and code that waits for a callback with a channel makes every function that may
// reach it async. The chassis draws it with the app's name and logo. Each screen lives in a package of its own that
// only the browser imports (auth/passkey/entry, auth/trusted_ip/entry), so the server and the edge never reach dom; the
// app lists the ones it uses in its browser side:
//
//	browser.Browser{…, SignIn: []view.EntryScreen{trustedipentry.Screen}}
type EntryScreen func(d BrowserDeps, done func(e Entry, open bool, err error))

// Entry is one entry screen as the mode fills it: the line under the title, the form, and the message line.
//
//	view.Entry{Subtitle: "Enter your key to continue", Form: loginForm.Render(), Message: loginMessage}
type Entry struct {
	Subtitle lang.Text
	Form     dom.Component
	Message  *dom.SignalString
}
