---
PLAN: "feat: view.Sync — this device's offline work as a layout shows it; view.NotifySaved says where a save landed"
EXECUTOR: local
REVIEWER: none
---

> Read AGENTS.md at the repo root before any change.
> **Local execution:** when the delivery check passes, mark it 🟢 local in the F3b row of
> `veltylabs/mjosefa-cms/docs/OFFLINE_FIRST_MASTER_PLAN.md` and stop. Never push, tag or publish (skill `master-plan`
> «Local execution»). `view` has local work of other waves (`action.go`, `lister.go`, `presenter.go`…): keep it.

# view — the offline state reaches the layout (offline-first F3b, part 1 of 4)

Master: `veltylabs/mjosefa-cms/docs/OFFLINE_FIRST_MASTER_PLAN.md` (D6, D10–D13). Next: `components/docs/PLAN_STATUS_BUTTON.md`,
`layout/docs/PLAN_SYNC_STATUS.md`, `appkit/docs/PLAN_SYNC_STATUS.md`.

## Why

- **D6** The connection state and the tray of refused changes are the chassis' (`layout/platformd`). `appkit` owns the
  `dbsync.Client`; `view` is the contract between `appkit` and a layout (`view.Session`). `view` gains the shape of that
  state, so the layout never imports `dbsync` (an app with no offline module does not carry it).
- **D10** After a save the person reads where it landed: «Saved» or «Saved on this device». Only the chassis knows
  whether the device reaches the server; a screen (`crudview`) calls `view.NotifySaved(n)` and never builds the text.
  Today `crudview` writes the Spanish literal «Guardado con éxito» (a key must be English, skill `translations`).

## Design gate

1. **Prior art:** `view.Notifier` + `view.UsesNotifier` (a capability the chassis has); `dbsync.Status`, `Client.OnStatus`,
   `Rejected`, `Dismiss` (the source appkit adapts).
2. **Novice-name test:** `view.Sync`, `view.SyncStatus`, `view.RefusedWrite`, `Session.Sync`, `view.SaveNotifier`,
   `view.NotifySaved`.
3. **Complexity ledger:** +1 interface of 4 methods, +2 structs, +1 `Session` field, +1 interface of 1 method, +1 func.
4. **Where it belongs:** `view` is the contract between a screen, `appkit` and a layout.
5. **What it deletes:** the literal «Guardado con éxito» (part 3 replaces it with `NotifySaved`).

## Stage 1 — the code (apply exactly)

New `sync.go`:

```go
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
```

`session.go`, in `type Session struct`, after `Notices`:

```go
	Sync    Sync              // this device's offline work (D6); nil when no module works offline
```

`notify.go`, after `type UsesNotifier interface {…}`:

```go
// SaveNotifier is a Notifier that knows where a save landed (D10): on the server, or only on this device.
type SaveNotifier interface {
	NotifySaved()
}

// textSaved is what a save says when the notifier does not know where it landed.
const textSaved = lang.Text("Saved")

// NotifySaved tells the person a save worked. A screen calls it instead of writing the text: the chassis says
// «Saved» or «Saved on this device». n nil does nothing.
func NotifySaved(n Notifier) {
	if n == nil {
		return
	}
	if s, ok := n.(SaveNotifier); ok {
		s.NotifySaved()
		return
	}
	n.Notify(msgtype.Success, lang.Translate(textSaved).String(), Auto())
}
```

## Stage 2 — test

New `tests/notify_saved_test.go`:

```go
package tests

import (
	"testing"

	"webtyp.com/msgtype"
	"webtyp.com/view"
)

type plainNotifier struct{ got []string }

func (n *plainNotifier) Notify(_ msgtype.Type, msg string, _ view.Duration) { n.got = append(n.got, msg) }

type placeNotifier struct {
	plainNotifier
	saved int
}

func (n *placeNotifier) NotifySaved() { n.saved++ }

// A screen says «Saved» through the chassis; a chassis that knows where the save landed says it itself.
func TestNotifySavedLetsTheChassisSayWhere(t *testing.T) {
	plain := &plainNotifier{}
	view.NotifySaved(plain)
	if len(plain.got) != 1 || plain.got[0] == "" {
		t.Fatalf("plain notifier got %q, want one «Saved»", plain.got)
	}
	place := &placeNotifier{}
	view.NotifySaved(place)
	if place.saved != 1 || len(place.got) != 0 {
		t.Fatalf("SaveNotifier: saved=%d, messages=%q; want NotifySaved once and no plain message", place.saved, place.got)
	}
	view.NotifySaved(nil) // no notifier: nothing to say, no panic
}
```

## Stage 3 — translations and documentation

- `langc sync .`: `Saved` already exists in `lang.json`; zero untranslated, zero reuse warnings.
- `README.md`: one paragraph «Offline state» — `Session.Sync` (nil = online only), `SyncStatus`, and `NotifySaved` for
  any screen that saves.

## Delivery check

```bash
gotest          # in view/ ✅
langc sync .    # 0 untranslated, 0 reuse warnings
grep -rn "^//go:build" sync.go tests/notify_saved_test.go   # → empty
```
