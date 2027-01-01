package ui

import "testing"

// TestListFollowingItsEndKeepsItsPlace: a list that follows its end, made anew
// while it is scrolled away from there, shows the rows it showed, and one at its
// end still shows that, with the rows that came.
func TestListFollowingItsEndKeepsItsPlace(t *testing.T) {
	for name, bind := range map[string]func(l *ListElement[int, int], s *ScrollState){
		"bound":    func(l *ListElement[int, int], s *ScrollState) { l.TrackScroll(s) },
		"in place": func(*ListElement[int, int], *ScrollState) {},
	} {
		t.Run(name, func(t *testing.T) {
			n, look := NewSignal(100), NewSignal(0)
			s := NewScrollState()
			var l *ListElement[int, int]
			tt := NewTester(func() {
				InPlaceOn(look.Get, func(int) {
					l = List(func() []int { return ints(n.Get()) }, self, textRow).RowHeight(20).FollowEnd()
					bind(l, s)
				})
			}, 200, 100)
			_, end, _, _, _ := tt.e.scrollLimits(l.id)
			l.ScrollBy(-300)
			tt.Frame()
			look.Set(1)
			tt.Frame()
			if _, y, _, _, _ := tt.e.scrollLimits(l.id); y != end-300 {
				t.Errorf("made anew, the list is at %v, was at %v", y, end-300)
			}
			l.ScrollBy(-end)
			tt.Frame()
			look.Set(3)
			tt.Frame()
			if _, y, _, _, _ := tt.e.scrollLimits(l.id); y != 0 {
				t.Errorf("made anew at its top, the list is at %v", y)
			}
			l.ScrollToEnd()
			tt.Frame()
			look.Set(2)
			n.Set(110)
			tt.Frame()
			if _, y, _, most, _ := tt.e.scrollLimits(l.id); y != most || most != end+200 {
				t.Errorf("made anew at its end, the list is at %v of %v", y, most)
			}
		})
	}
}
