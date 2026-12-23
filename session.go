package view

import (
	"webtyp.com/document"
	"webtyp.com/dom"
	"webtyp.com/events"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/time"
)

// Blocked says why the app shows a message instead of its screens; the zero value shows the screens.
type Blocked uint8

const (
	NotBlocked         Blocked = iota
	ServerDidNotAnswer         // asking who is signed in got no answer (D76)
	CouldNotStart              // the session could not be built on this device; Run logged why
)

// Session is everything appkit hands to a Layout once it has built the app's modules for the browser: the app does not know how it is drawn.
//
//	layout.Show(view.Session{Name: "Mjosefa", Caller: caller, Zone: zone, Screens: screens, User: who, SignOut: signOut, Log: log})
type Session struct {
	Name             string            // the app's name (appkit.App.Name): titles the entry screens and the chassis; the logo is the one derived from docs/logo/logo.png
	Caller           router.Caller     // the connection to the server, for the screens
	Notices          events.Subscriber // server notices stream for signed-in users (sse.UserNotices); nil when not signed in
	Sync             Sync              // this device's offline work (D6); nil when no module works offline
	ServerConnection ServerConnection  // whether the server answers now (D23); nil when nobody is signed in
	Zone             time.Zone
	Screens          []Screen // the menu, in the order of the app's modules (the first one opens first)

	User         User         // who is signed in; zero when nobody is
	Entries      []Entry      // the entry screens of the sign-in modes open at this door, in the app's order; shown while User is zero
	Blocked      Blocked      // why the chassis shows a message instead of the screens
	SignOut      func()       // ends the session; nil when the app has no sign-in
	IdleSeconds  int          // seconds without activity before SignOut runs; 0 = 30 minutes
	KeepAlive    func()       // refreshes the server session while the user is active; nil when none
	SecondFactor SecondFactor // verifies or enrolls a second factor for the active session; nil when none

	Log func(...any) // where the layout writes warnings
}

// Layout is how appkit sees the framework's one panel layout (layout/app, ARCHITECTURE D97): it draws a Session. The generated main hands it in; appkit never imports it.
//
//	browser.Run(config.App, config.Browser, layoutapp.New(devtools.Menu()))
type Layout interface {
	Show(Session)
}

// RecordForm is what a layout needs to draw the creation form of one screen's entity (view.BrowserDeps.OpenForm).
type RecordForm struct {
	Presenter Presenter                                               // the presenter of the module's menu screen: its form and its Saver
	Start     []fmt.KeyValue                                          // fields already written: Key is a field name of the entity
	ID        string                                                  // the record to edit (BrowserDeps.OpenRecord); "" creates a new one
	IDs       model.IDGenerator                                       // ids for the new record
	Can       func(resource model.Resource, action model.Action) bool // the signed-in person's permissions; nil offers nothing
	Documents *document.Catalog                                       // the app's printable-document engines, for a record that prints (BrowserDeps.Documents)
	OnSaved   func(RecordResult)                                      // the record exists and the person is done with it
	OnCancel  func()                                                  // the person left without creating it (editing has no cancel: each field is saved)
}

// RecordForms is a Layout that also draws the form of a screen, to create a record or to edit one; appkit fills
// BrowserDeps.OpenForm and OpenRecord with it.
// The framework's one panel layout (layout/app) has it (ARCHITECTURE D96, D97).
//
//	if f, ok := layout.(view.RecordForms); ok { d.OpenForm = … f.NewRecordForm(view.RecordForm{Presenter: p, …}) … }
type RecordForms interface {
	NewRecordForm(f RecordForm) dom.Component
}
