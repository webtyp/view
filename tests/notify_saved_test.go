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
