package textarea

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestCursorTextField(t *testing.T) {
	t.Parallel()

	ta := New()
	ta.SetVirtualCursor(false)
	ta.SetWidth(16)
	ta.SetHeight(4)
	ta.Placeholder = "Type..."

	if c := ta.Cursor(); c != nil {
		t.Fatalf("blurred textarea returned cursor %+v", c)
	}

	ta.Focus()
	c := ta.Cursor()
	if c == nil || c.TextField == nil {
		t.Fatal("expected TextField for focused textarea")
	}
	wantOps := tea.FieldInsert | tea.FieldBackspace | tea.FieldDelete | tea.FieldMove | tea.FieldEnds
	if got := *c.TextField; got != (tea.TextField{Before: 0, After: 0, Room: ta.Width(), Ops: wantOps}) {
		t.Fatalf("placeholder: got %+v (width=%d)", got, ta.Width())
	}

	ta.SetValue("hi你好")
	ta.SetCursorColumn(3)
	if got := *ta.Cursor().TextField; got != (tea.TextField{Before: 4, After: 2, Room: ta.Width() - 4, Ops: wantOps}) {
		t.Fatalf("wide mid: got %+v", got)
	}

	ta.CharLimit = 4
	if got := *ta.Cursor().TextField; got.Ops != wantOps&^tea.FieldInsert {
		t.Fatalf("charlimit reached: got %+v", got)
	}
	ta.CharLimit = 0

	ta.SelectAll()
	if tf := ta.Cursor().TextField; tf != nil {
		t.Fatalf("selection emitted TextField %+v", tf)
	}
	ta.ClearSelection()

	// Soft-wrapped line: row 0 disables edit/move ops; row 1 excludes space and keeps move.
	ta.SetValue("hello world")
	ta.SetCursorColumn(2)
	if got := *ta.Cursor().TextField; got.Ops != tea.FieldInsert || got.Except != "" {
		t.Fatalf("wrapped row 0: got %+v (width=%d)", got, ta.Width())
	}
	ta.SetCursorColumn(8)
	if got := *ta.Cursor().TextField; got.Ops != tea.FieldInsert|tea.FieldMove || got.Except != " " || got.Before != 2 || got.After != 3 {
		t.Fatalf("wrapped row 1: got %+v", got)
	}

	// A word that fills the row leaves the cursor on the next one, and moves
	// there with the next letter.
	exact := ""
	for range ta.Width() {
		exact += "x"
	}
	ta.SetValue(exact)
	ta.CursorEnd()
	if got := ta.Cursor().TextField; got != nil {
		t.Fatalf("exact-width wrap: got %+v", got)
	}

	// Border and top padding must not hide the hint on the bottom visible row.
	styles := ta.Styles()
	styles.Focused.Base = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).PaddingTop(1)
	ta.SetStyles(styles)
	ta.SetHeight(2)
	ta.SetValue("a\nb")
	if c := ta.Cursor(); c == nil || c.TextField == nil {
		t.Fatalf("bordered bottom row lost TextField: cursor=%+v", c)
	}

	// Trailing space that exceeds width must not emit After > Room.
	ta.SetStyles(DefaultStyles(false))
	ta.SetWidth(5)
	ta.SetValue("abcde ")
	ta.SetCursorColumn(0)
	if c := ta.Cursor(); c != nil && c.TextField != nil && c.TextField.After > c.TextField.Room {
		t.Fatalf("trailing space emitted After > Room: %+v", *c.TextField)
	}
}
