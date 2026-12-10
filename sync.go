package view

import "webtyp.com/time"

// SyncStatus is this device's offline work now (D6, D10–D13).
type SyncStatus struct {
	Online    bool      // the last request to the server got an answer
	Pending   int       // changes kept only on this device, not sent yet
	Refused   int       // changes the server refused: the tray
	LastSync  time.Nano // when everything was last sent; 0 = not since this page opened
	Persisted bool      // the browser promised to keep what is saved on this device
}

// RefusedWrite is one change the server refused, as the tray lists it.
type RefusedWrite struct {
	ID     string
	Op     string    // the operation, as the device queued it
	Reason string    // the server's answer
	At     time.Nano // when the person made it
}

// Sync is this device's offline work as a layout shows it. appkit gives one over dbsync when a module works offline;
// a nil Session.Sync means every change goes straight to the server.
//
// Refused and Dismiss read the device's database and block: call them from a goroutine, never from a JavaScript
// event handler (skill wasm).
type Sync interface {
	Status() SyncStatus
	OnStatus(fn func(SyncStatus)) // fn runs on every change, from the sync goroutine
	Refused() ([]RefusedWrite, error)
	Dismiss(id string) error
}
