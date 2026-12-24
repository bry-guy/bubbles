package textinput

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestCursorTextField(t *testing.T) {
	t.Parallel()

	ti := New()
	ti.SetVirtualCursor(false)
	ti.SetWidth(20)
	ti.Placeholder = "Search"

	if c := ti.Cursor(); c != nil {
		t.Fatalf("blurred input returned cursor %+v", c)
	}

	ti.Focus()
	c := ti.Cursor()
	if c == nil || c.TextField == nil {
		t.Fatal("expected TextField for focused input with width")
	}
	wantOps := tea.FieldInsert | tea.FieldBackspace | tea.FieldDelete | tea.FieldMove | tea.FieldEnds
	if got := *c.TextField; got != (tea.TextField{Before: 0, After: 0, Room: 21, Ops: wantOps}) {
		t.Fatalf("placeholder: got %+v", got)
	}

	ti.SetValue("hi你好")
	ti.SetCursor(3) // after "hi你", before "好"
	if got := *ti.Cursor().TextField; got != (tea.TextField{Before: 4, After: 2, Room: 17, Ops: wantOps}) {
		t.Fatalf("wide mid: got %+v", got)
	}

	ti.CharLimit = 6
	if got := *ti.Cursor().TextField; got != (tea.TextField{Before: 4, After: 2, Room: 5, Ops: wantOps}) {
		t.Fatalf("charlimit remaining: got %+v", got)
	}

	ti.CharLimit = 4
	if got := *ti.Cursor().TextField; got.Ops != wantOps&^tea.FieldInsert {
		t.Fatalf("charlimit reached: got %+v", got)
	}
	ti.CharLimit = 0

	ti.EchoMode = EchoPassword
	if tf := ti.Cursor().TextField; tf != nil {
		t.Fatalf("password field emitted TextField %+v", tf)
	}
	ti.EchoMode = EchoNone
	if tf := ti.Cursor().TextField; tf != nil {
		t.Fatalf("echo-none field emitted TextField %+v", tf)
	}
	ti.EchoMode = EchoNormal

	ti.SetValue("abcdefghijklmnopqrstuvwxyz")
	if tf := ti.Cursor().TextField; tf != nil {
		t.Fatalf("scrolled field emitted TextField %+v", tf)
	}

	ti.SetValue("ok")
	ti.SetWidth(0)
	if tf := ti.Cursor().TextField; tf != nil {
		t.Fatalf("zero-width field emitted TextField %+v", tf)
	}

	ti.SetWidth(20)
	ti.SetVirtualCursor(true)
	if c := ti.Cursor(); c != nil {
		t.Fatalf("virtual cursor returned %+v", c)
	}
}
