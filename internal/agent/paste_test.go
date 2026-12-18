package agent

import "testing"

func TestBracketedPasteTracking(t *testing.T) {
	s := &Session{}
	if s.BracketedPaste() {
		t.Fatal("paste mode starts off")
	}
	s.applyPasteModes([]byte("hello \x1b[?2004h world"))
	if !s.BracketedPaste() {
		t.Fatal("the enable sequence should turn paste mode on")
	}
	s.applyPasteModes([]byte("\x1b[?2004l"))
	if s.BracketedPaste() {
		t.Fatal("the disable sequence should turn it off")
	}
	// The last marker in one chunk wins.
	s.applyPasteModes([]byte("\x1b[?2004h\x1b[?2004l\x1b[?2004h"))
	if !s.BracketedPaste() {
		t.Fatal("the last marker should win")
	}
}

func TestBracketedPasteNilSession(t *testing.T) {
	var s *Session
	if s.BracketedPaste() {
		t.Fatal("a nil session has no paste mode")
	}
}
