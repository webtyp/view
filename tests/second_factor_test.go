package tests

import (
	"testing"

	"webtyp.com/view"
)

func TestSecondFactor_ZeroValueIsNil(t *testing.T) {
	var deps view.BrowserDeps
	var sess view.Session
	if deps.SecondFactor != nil {
		t.Fatal("BrowserDeps.SecondFactor must be nil by default (closed by default)")
	}
	if sess.SecondFactor != nil {
		t.Fatal("Session.SecondFactor must be nil by default (closed by default)")
	}
}
