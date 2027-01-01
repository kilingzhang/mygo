package ui

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// A part made anew in place goes on from what showed: where it scrolled, a
// press on it, its colors on their way, with no Enter played again.
func TestInPlaceGoesOn(t *testing.T) {
	version := NewSignal(0)
	clicks := 0
	entered := style.Opacity(0)
	var row, button, scroll Element
	fade := Animate(&Transition{Animation: Animation{Duration: time.Second, Ease: Linear}, Colors: true, Opacity: true})
	tt := NewTester(func() {
		Column().Style(style.Width(300), style.Height(300)).Children(func() {
			InPlaceOn(version.Get, func(v int) {
				row = Row().Key("row").Style(style.Width(300), style.Height(50), fade, style.Enter(entered), style.Background(style.RGB(uint8(v)*200, 0, 0)))
				button = ButtonBase().Key("button").Style(style.Width(100), style.Height(40)).OnClick(func() { clicks++ })
				scroll = ScrollView().Style(style.Width(300), style.Height(100)).Children(func() {
					for range 20 + v {
						Box().Style(style.Width(10), style.Height(50))
					}
				})
			})
		})
	}, 300, 300)
	tt.Frame()
	tt.Advance(2 * time.Second)
	b := scroll.Bounds()
	tt.Scroll(Point{X: b.X + 5, Y: b.Y + 5}, 0, 120)
	tt.Advance(2 * time.Second)
	_, was, _, _, _ := tt.e.scrollLimits(scroll.node())
	if was == 0 {
		t.Fatal("it did not scroll")
	}
	at := button.Bounds()
	tt.PressButton(Point{X: at.X + 5, Y: at.Y + 5}, 0, 1)
	old := button.node()
	version.Set(1)
	tt.Frame()
	if button.node() == old || button.node() == 0 {
		t.Fatal("the part was not made anew")
	}
	if _, y, _, _, _ := tt.e.scrollLimits(scroll.node()); y != was {
		t.Errorf("scrolled to %v, want %v as before", y, was)
	}
	if o := shownAt(tt, row); o != 1 {
		t.Errorf("the row enters again: opacity %v", o)
	}
	tt.Advance(500 * time.Millisecond)
	if c := tt.e.paintStyle(row.node()).Background; c.R < 80 || c.R > 120 {
		t.Errorf("half way its background is %v, want about 100 red", c)
	}
	tt.Release(Point{X: at.X + 5, Y: at.Y + 5})
	if clicks != 1 {
		t.Errorf("%d clicks of a press the part was made anew in, want 1", clicks)
	}
}

// What is new in a part comes in, what is gone leaves, and what stays does
// neither.
func TestInPlaceEntersAndExits(t *testing.T) {
	names := NewSignal("a b")
	fade := Animate(&Transition{Animation: Animation{Duration: time.Second, Ease: Linear}, Opacity: true})
	els := map[string]Element{}
	tt := NewTester(func() {
		Column().Children(func() {
			InPlaceOn(names.Get, func(n string) {
				Column().Children(func() {
					for _, name := range strings.Fields(n) {
						els[name] = Text(name).Key(name).Style(style.Height(20), fade, style.Enter(style.Opacity(0)), style.Exit(style.Opacity(0)))
					}
				})
			})
		})
	}, 300, 300)
	tt.Frame()
	tt.Advance(2 * time.Second)
	a := els["a"]
	names.Set("b c")
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	shows := func(name string) float32 { return shownAt(tt, els[name]) }
	if o := shows("b"); o != 1 {
		t.Errorf("b, which stays, shows at %v", o)
	}
	if o := shows("c"); o < 0.4 || o > 0.6 {
		t.Errorf("c, which came, shows at %v, want about half", o)
	}
	if a.node() == 0 || shownAt(tt, a) < 0.4 || shownAt(tt, a) > 0.6 {
		t.Error("a does not leave as its Exit says")
	}
	tt.Advance(time.Second)
	if a.node() != 0 {
		t.Error("a is still there")
	}
}

// A menu opened in a part stays open as the part is made anew: it does not
// come in again, and what was typed in it goes on.
func TestInPlaceKeepsLayers(t *testing.T) {
	version, open, text := NewSignal(0), NewSignal(false), NewSignal("")
	var panel Element
	tt := NewTester(func() {
		Column().Children(func() {
			InPlaceOn(version.Get, func(v int) {
				button := ButtonBase().Key("open").Style(style.Width(50), style.Height(20)).OnClick(func() { open.Set(true) })
				PopoverBase(button, open, func(p Element) {
					panel = p
					p.Style(style.Width(100), style.Height(80), Animate(&Transition{Animation: Animation{Duration: time.Second}, Opacity: true}), style.Enter(style.Opacity(0)), style.Exit(style.Opacity(0)))
					TextInputBase(text).Key("find").Style(style.Width(80), style.Height(20)).AutoFocus()
				})
			})
		})
	}, 300, 300)
	tt.Frame()
	open.Set(true)
	tt.Frame()
	tt.Advance(2 * time.Second)
	tt.Type("ab")
	was := panel.node()
	version.Set(1)
	tt.Frame()
	if panel.node() == was {
		t.Fatal("the part was not made anew")
	}
	if n := len(tt.e.layers); n != 1 {
		t.Errorf("%d layers, want the one", n)
	}
	if o := shownAt(tt, panel); o != 1 {
		t.Errorf("the menu comes in again: opacity %v", o)
	}
	tt.Type("c")
	if text.Get() != "abc" {
		t.Errorf("typed %q, want abc", text.Get())
	}
	open.Set(false)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if n := len(tt.e.layers); n != 0 {
		t.Errorf("%d layers once closed", n)
	}
}

// The keyboard stays where it is in a dialog that is made anew with its part,
// whatever takes it as the dialog opens.
func TestInPlaceKeepsTheFocusOfADialog(t *testing.T) {
	version, open, a, b := NewSignal(0), NewSignal(true), NewSignal(""), NewSignal("")
	asks := map[string]func(panel, field Element){
		"first":     func(_, _ Element) {},
		"panel":     func(panel, _ Element) { panel.TabStop(false).Focus() },
		"autofocus": func(_, field Element) { field.AutoFocus() },
	}
	for name, ask := range asks {
		t.Run(name, func(t *testing.T) {
			version.Set(0)
			a.Set("")
			b.Set("")
			tt := NewTester(func() {
				InPlaceOn(version.Get, func(int) {
					DialogBase(open, func(_, panel Element) {
						panel.Style(style.Width(200), style.Height(100))
						field := TextInputBase(a).Style(style.Width(80), style.Height(20))
						TextInputBase(b).Label("second").Style(style.Width(80), style.Height(20))
						ask(panel, field)
					})
				})
			}, 300, 300)
			tt.Frame()
			second, _ := tt.AccessNamed("second")
			tt.ClickAt(Point{second.Bounds.X + 5, second.Bounds.Y + 5})
			tt.Type("one")
			for n := range 2 {
				version.Set(n + 1)
				tt.Frame()
				tt.Frame()
			}
			if tt.Type(" two"); a.Get() != "" || b.Get() != "one two" {
				t.Errorf("typed %q and %q", a.Get(), b.Get())
			}
		})
	}
}

// A context menu stays where it was asked for as the part with its target is
// made anew, with the item the keys were on, and opens elsewhere the next time.
// The target may be a row of a list, which makes its rows later.
func TestInPlaceKeepsAContextMenu(t *testing.T) {
	for _, list := range []bool{false, true} {
		t.Run(fmt.Sprintf("in a list: %v", list), func(t *testing.T) {
			version, open := NewSignal(0), NewSignal(false)
			chosen, opened := "", 0
			tt := NewTester(func() {
				InPlaceOn(version.Get, func(v int) {
					row := func() {
						row := Box().Style(style.Width(200), style.Height(200))
						m := ContextMenuBase(row, open)
						m.Popup(func(panel Element) {
							opened++
							panel.Style(style.Width(80), Animate(&Transition{Animation: Animation{Duration: time.Second}, Opacity: true}), style.Enter(style.Opacity(0)), style.Exit(style.Opacity(0)))
							for _, word := range []string{"Copy", "Move"} {
								m.Item().Style(style.Height(20)).OnClick(func() { chosen = fmt.Sprint(word, " ", v) }).Children(func() { Text(word) })
							}
						})
					}
					if !list {
						row()
						return
					}
					List(func() []int { return []int{1} }, func(i int) int { return i }, func(int, ListRow) { row() }).Style(style.Width(200), style.Height(200))
				})
			}, 300, 300)
			tt.Frame()
			tt.RightClickAt(Point{60, 90})
			tt.Frame()
			tt.Advance(2 * time.Second)
			tt.Key(0, KeyDown)
			was, _ := tt.Find("Copy")
			version.Set(1)
			tt.Frame()
			if now, ok := tt.Find("Copy"); !ok || now != was || was.X < 60 || was.Y < 90 {
				t.Fatalf("the menu shows at %v, before at %v", now, was)
			}
			if opened != 2 || len(tt.e.layers) != 1 {
				t.Errorf("opened %d times, %d layers", opened, len(tt.e.layers))
			}
			if list {
				// Its rows are new, and the keys begin in the menu.
				tt.Key(0, KeyDown)
			}
			if tt.Key(0, KeyEnter); chosen != "Copy 1" || open.Get() {
				t.Errorf("chose %q, open %v", chosen, open.Get())
			}
			tt.Advance(2 * time.Second)
			tt.RightClickAt(Point{100, 30})
			tt.Frame()
			if now, _ := tt.Find("Copy"); now.X-was.X != 40 || now.Y-was.Y != -60 {
				t.Errorf("it opens at %v, first at %v", now, was)
			}
		})
	}
}

// A part waits while something in it follows the pointer, and hovering it
// tells what is around it nothing.
func TestInPlaceWaitsAndHovers(t *testing.T) {
	version := NewSignal(0)
	made, moves := 0, 0
	var around, over []bool
	var knob Element
	tt := NewTester(func() {
		Column().Style(style.Width(200), style.Height(200)).OnHover(func(in bool) { around = append(around, in) }).Children(func() {
			InPlaceOn(version.Get, func(v int) {
				made++
				knob = Box().Style(style.Width(100), style.Height(100)).OnHover(func(in bool) { over = append(over, in) }).
					OnPointer(func(ev PointerEvent) {
						if ev.Kind == PointerMove {
							moves++
						}
					})
			})
		})
	}, 300, 300)
	tt.Frame()
	tt.MoveTo(Point{X: 10, Y: 10})
	tt.Frame()
	version.Set(1)
	tt.Frame()
	tt.Frame()
	if made != 2 || len(around) != 1 || len(over) != 2 || !over[1] {
		t.Errorf("made %d times, around hears %v, it hears %v", made, around, over)
	}
	tt.PressButton(Point{X: 10, Y: 10}, 0, 1)
	version.Set(2)
	tt.Frame()
	tt.MoveTo(Point{X: 20, Y: 20})
	if made != 2 || moves != 1 {
		t.Errorf("while dragged made %d times, heard %d moves", made, moves)
	}
	tt.Release(Point{X: 20, Y: 20})
	tt.Frame()
	tt.Frame()
	if made != 3 {
		t.Errorf("made %d times once let go, want 3", made)
	}
	_ = knob
}

func shownAt(tt *Tester, el Element) float32 {
	if o, ok := tt.e.paintStyle(el.node()).Opacity.Value(); ok {
		return o
	}
	return 1
}

// A press that has its part made anew, as it takes the focus from a text input
// or by its own handler, clicks what took over.
func TestInPlacePressThatMakesItAnew(t *testing.T) {
	for name, press := range map[string]bool{"by the focus": false, "by its handler": true} {
		t.Run(name, func(t *testing.T) {
			round, clicked, text := NewSignal(0), 0, NewSignal("")
			again := func() { round.Set(round.Peek() + 1) }
			tt := NewTester(func() {
				Column().Children(func() {
					TextInput(text).OnFocus(func(bool) { again() })
					InPlaceOn(round.Get, func(n int) {
						b := ButtonBase().Label("Go").Style(style.Width(80), style.Height(30))
						if press {
							b.OnPointer(func(ev PointerEvent) { again() })
						}
						b.OnClick(func() { clicked++ })
					})
				})
			}, 200, 200)
			tt.ClickAt(Point{X: 20, Y: 10})
			was := round.Peek()
			if err := tt.Click("Go"); err != nil {
				t.Fatal(err)
			}
			if clicked != 1 || round.Peek() == was {
				t.Fatalf("clicked %d times, made anew %d times", clicked, round.Peek()-was)
			}
		})
	}
}

// A field whose signal the view makes anew keeps what is selected in it.
func TestInPlaceKeepsSelection(t *testing.T) {
	version, name := NewSignal(0), "New name"
	tt := NewTester(func() {
		InPlaceOn(version.Get, func(int) {
			text := NewSignal(name)
			Watch(text.Get, func(now, _ string) { name = now })
			TextInputBase(text).Style(style.Width(80), style.Height(20))
		})
	}, 300, 300)
	tt.ClickAt(Point{10, 10})
	tt.Key(Cmd, KeyA)
	version.Set(1)
	tt.Frame()
	if tt.Type("Plan"); name != "Plan" {
		t.Errorf("typing over what was selected makes %q", name)
	}
}

// The keyboard stays in the field it is in as others come in before it.
func TestInPlaceKeepsFocusByKey(t *testing.T) {
	lines, text := NewSignal(0), NewSignal("")
	var heard []string
	tt := NewTester(func() {
		InPlaceOn(lines.Get, func(n int) {
			Column().Children(func() {
				for i := range n {
					Row().Key(i).Children(func() {
						TextInputBase(NewSignal("line")).Style(style.Width(80), style.Height(20))
					})
				}
				Row().Key("add").Children(func() {
					TextInputBase(text).Style(style.Width(80), style.Height(20)).OnFocus(func(in bool) { heard = append(heard, fmt.Sprint(n, in)) })
				})
			})
		})
	}, 300, 300)
	tt.ClickAt(Point{10, 10})
	tt.Type("a")
	lines.Set(1)
	tt.Frame()
	tt.Type("b")
	lines.Set(2)
	tt.Frame()
	tt.Type("c")
	if text.Peek() != "abc" {
		t.Errorf("typed %q, want abc", text.Peek())
	}
	if got := strings.Join(heard, " "); got != "0 true 1 true 2 true" {
		t.Errorf("the fields heard %q", got)
	}
}

// A part made anew in place as something else, whose field says with the same
// state that it has the focus, takes the focus over.
func TestInPlaceHandsABoundFocusToAnotherField(t *testing.T) {
	focused, page := false, NewSignal(0)
	tt := NewTester(func() {
		InPlaceOn(page.Get, func(at int) {
			bound := NewSignalFunc(focused, func(was, now bool) bool { focused = now; return was == now })
			field := func() { TextInputBase(NewSignal("")).Label("box").FocusBind(bound, true).Style(style.Width(80), style.Height(20)) }
			if at == 0 {
				field()
				return
			}
			Column().Children(func() {
				Text("begun")
				Row().Children(field)
			})
		})
	}, 300, 300)
	tt.ClickAt(Point{10, 10})
	if !focused {
		t.Fatal("the press did not focus the field")
	}
	page.Set(1)
	tt.Frame()
	tt.Frame()
	if !focused || tt.e.focused == 0 {
		t.Errorf("focused %v, the focus is on %v", focused, tt.e.focused)
	}
}

// A text input whose focus is bound keeps it, with its caret and how far it
// is scrolled, and its signal never says it went.
func TestInPlaceKeepsABoundFocus(t *testing.T) {
	for _, own := range []bool{false, true} {
		look, text, in := NewSignal(0), NewSignal(strings.Repeat("line\n", 20)), NewSignal(false)
		var heard []bool
		var box *TextAreaElement
		tt := NewTester(func() {
			Watch(in.Get, func(now, _ bool) { heard = append(heard, now) })
			InPlaceOn(look.Get, func(int) {
				bound := in
				if own {
					// Made anew with the part, as one of a record's fields.
					bound = NewSignal(in.Peek())
					Watch(bound.Get, func(now, _ bool) { in.Set(now) })
				}
				TextInputBase(NewSignal("")).Style(style.Width(80), style.Height(20))
				box = TextAreaBase(text)
				box.FocusBind(bound, true).Style(style.Width(80), style.Height(50))
			})
		}, 300, 300)
		tt.ClickAt(Point{10, 30})
		tt.Key(Cmd, KeyDown)
		tt.Type("a")
		tt.Frame()
		_, before := box.TextAnchorCaret()
		at := tt.Image()
		look.Set(1)
		tt.Frame()
		tt.Frame()
		if _, now := box.TextAnchorCaret(); now != before || !in.Peek() {
			t.Errorf("own %v: the caret is at %d, was %d; bound %v", own, now, before, in.Peek())
		}
		if !bytes.Equal(at.Pix, tt.Image().Pix) {
			t.Errorf("own %v: it shows something else", own)
		}
		tt.Type("b")
		if !strings.HasSuffix(text.Peek(), "ab") {
			t.Errorf("own %v: typed %q", own, text.Peek())
		}
		if fmt.Sprint(heard) != "[false true]" {
			t.Errorf("own %v: the signal said %v", own, heard)
		}
	}
}

// A finger that drags a slider in a page over the part keeps it: the part is
// made anew once the finger lets go.
func TestInPlaceWaitsForADragInALayer(t *testing.T) {
	value, made, open := NewSignal(0.0), 0, NewSignal(true)
	tt := NewTester(func() {
		InPlaceOn(func() float64 { return value.Get() }, func(float64) {
			made++
			Box().Style(style.Width(200), style.Height(200)).Children(func() {
				Show(open.Get, func() {
					Overlay(func() {
						StepSlider(value, 0, 10, 1).Label("Size").Style(style.Width(200))
					})
				})
			})
		})
	}, 200, 200)
	at, ok := tt.AccessByRole(RoleSlider, "Size")
	if !ok {
		t.Fatal("no slider")
	}
	y := at.Bounds.Y + 10
	tt.FingerDown(Point{X: 10, Y: y})
	before := value.Peek()
	for x := float32(10); x <= 190; x += 20 {
		tt.FingerMove(Point{X: x, Y: y})
		tt.Frame()
		if value.Peek() < before {
			t.Fatalf("at %v the value fell from %v to %v", x, before, value.Peek())
		}
		before = value.Peek()
	}
	if made != 1 {
		t.Errorf("made %d times under the finger", made)
	}
	tt.FingerUp(Point{X: 190, Y: y})
	tt.Frame()
	if made != 2 || value.Peek() < 9 {
		t.Errorf("after the drag: made %d times, at %v", made, value.Peek())
	}
}

// A dialog that a row of a list opened stays as it is while the list is made
// anew, though its rows come with the next layout.
func TestInPlaceKeepsADialogOfARow(t *testing.T) {
	version, open := NewSignal(0), NewSignal(true)
	tt := NewTester(func() {
		InPlaceOn(version.Get, func(int) {
			List(func() []int { return []int{1} }, func(i int) int { return i }, func(int, ListRow) {
				Box().Style(style.Width(200), style.Height(40))
				DialogBase(open, func(_, panel Element) {
					panel.Style(Animate(&Transition{Animation: Animation{Duration: time.Second}, Position: true}), style.Enter(style.Y(200)), style.Exit(style.Y(200)))
					Text("Delete it?")
				})
			}).Style(style.Width(200), style.Height(200))
		})
	}, 300, 300)
	tt.Advance(2 * time.Second)
	was, _ := tt.Find("Delete it?")
	version.Set(1)
	for range 3 {
		tt.Frame()
		if now, ok := tt.Find("Delete it?"); !ok || now != was || len(tt.e.layers) != 1 {
			t.Fatalf("the dialog shows at %v, before at %v, %d layers", now, was, len(tt.e.layers))
		}
	}
}
