package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"

	"github.com/egoist/mygo/style"
)

// A list box built by hand: its options say which one is selected, and
// the text area with the focus has it as its active descendant. They take
// no focus of their own, the text area keeping it; pressing one, as
// Windows' SelectionItem.Select and ATK's add_selection do, clicks it.
// (SelectBase's and ComboboxBase's list boxes are TestSelectBase's and
// TestComboboxBase's.)
func TestListBoxBuiltByHand(t *testing.T) {
	message := NewSignal("")
	own := NewSignal(0)
	clicks := 0
	tt := NewTester(func() {
		Column().Children(func() {
			area := TextAreaBase(message)
			area.Label("message").Style(style.Width(200), style.Height(40))
			Column().Role(RoleListBox).Label("own-list").Children(func() {
				for i, v := range []string{"x", "y"} {
					opt := Row().Role(RoleOption).Label("own-" + v).AccessSelected(func() bool { return own.Get() == i })
					opt.OnClick(func() {
						own.Set(i)
						clicks++
						area.ActiveDescendant(opt)
					})
					opt.Children(func() { Text(v) })
					if i == own.Peek() {
						area.ActiveDescendant(opt)
					}
				}
			})
		})
	}, 400, 600)
	if err := tt.Click("message"); err != nil {
		t.Fatal(err)
	}
	if n, _ := accessNodeOf(tt, "own-list"); n.Role != platform.RoleList {
		t.Errorf("the list box reads %+v", n)
	}
	x, _ := accessNodeOf(tt, "own-x")
	y, _ := accessNodeOf(tt, "own-y")
	if x.Role != platform.RoleListItem || x.States&platform.AccessSelected == 0 || y.States&platform.AccessSelected != 0 || y.States&platform.AccessSelectable == 0 {
		t.Errorf("the options read %+v and %+v", x, y)
	}
	if f := tt.accessTree().Focus; f != x.ID {
		t.Errorf("assistive technology is on %d, not the active option %d", f, x.ID)
	}
	if y.Actions&platform.ActionFocus != 0 || y.Actions&platform.ActionPress == 0 {
		t.Errorf("an option built by hand offers %v", y.Actions)
	}
	tt.send(platform.SurfaceEvent{Kind: platform.AccessAction, ID: y.ID, Action: platform.AccessPress})
	tt.Frame()
	wantFocus(t, tt, "message")
	if own.Peek() != 1 || clicks != 1 || tt.accessTree().Focus != y.ID {
		t.Errorf("pressing own-y: chose %d with %d clicks, assistive technology on %d", own.Peek(), clicks, tt.accessTree().Focus)
	}
	if y, _ := accessNodeOf(tt, "own-y"); y.States&platform.AccessSelected == 0 {
		t.Errorf("pressed, own-y reads %v", y.States)
	}
}

// The rows of a List shown as a list box say nothing themselves: its
// options are read once, and what stands between them is no option.
func TestListShownAsAListBox(t *testing.T) {
	tt := NewTester(func() {
		List([]string{"Suggested", "x", "y"}, func(s string) string { return s }, func(s string, r ListRow) {
			if s == "Suggested" {
				Text(s)
				return
			}
			ButtonBase().Role(RoleOption).Label(s).AccessSelected(s == "y")
		}).RowHeight(20).Role(RoleListBox).Label("Fonts")
	}, 200, 200)
	var got []string
	for _, info := range tt.AccessAll() {
		if info.Role == RoleListItem {
			got = append(got, info.Name)
		}
	}
	if len(got) != 2 || got[0] != "x" || got[1] != "y" || !tt.HasText("Suggested") {
		t.Errorf("the list box offers %q", got)
	}
	if n, _ := accessNodeOf(tt, "y"); n.States&platform.AccessSelected == 0 {
		t.Errorf("the option chosen reads %+v", n)
	}
}
