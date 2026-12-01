package tests

import (
	"testing"

	"webtyp.com/fmt"
	"webtyp.com/msgtype"
	"webtyp.com/view"
)

type spyNotifier struct {
	types []msgtype.Type
	msgs  []string
}

func (s *spyNotifier) Notify(t msgtype.Type, msg string, _ view.Duration) {
	s.types = append(s.types, t)
	s.msgs = append(s.msgs, msg)
}

type detailError struct {
	full   string
	detail string
}

func (e detailError) Error() string   { return e.full }
func (e detailError) Message() string { return e.detail }

func TestErrorMessage(t *testing.T) {
	if got := view.ErrorMessage(nil); got != "" {
		t.Fatalf("nil error: got %q, want empty", got)
	}
	err := detailError{
		full:   "rpc: 409 room already has a shift in that time range",
		detail: "room already has a shift in that time range",
	}
	if got := view.ErrorMessage(err); got != "room already has a shift in that time range" {
		t.Fatalf("detailError: got %q, want clean detail without rpc prefix", got)
	}
	plain := fmt.Err("something went wrong")
	if got := view.ErrorMessage(plain); got != "something went wrong" {
		t.Fatalf("plain error: got %q, want %q", got, "something went wrong")
	}
}

func TestNotifySave(t *testing.T) {
	n := &spyNotifier{}
	if !view.NotifySave(n, nil) {
		t.Fatal("expected true on nil err")
	}
	if len(n.types) != 1 || n.types[0] != msgtype.Success || n.msgs[0] != "Saved" {
		t.Fatalf("expected Success/Saved, got %v %v", n.types, n.msgs)
	}
	err := detailError{full: "rpc: 409 conflict", detail: "conflict"}
	if view.NotifySave(n, err) {
		t.Fatal("expected false on non-nil err")
	}
	if len(n.types) != 2 || n.types[1] != msgtype.Error || n.msgs[1] != "conflict" {
		t.Fatalf("expected Error/conflict, got %v %v", n.types, n.msgs)
	}
}
