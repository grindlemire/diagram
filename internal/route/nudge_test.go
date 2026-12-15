package route

import "testing"

// A segment that can't move past another's line goes on the side it can
// reach; segments that can go either way are left to the turns.
func TestReachOrder(t *testing.T) {
	for _, tc := range []struct {
		name   string
		a, b   *member
		sa, sb [2]float64
		want   int
	}{
		// From large: both on y=570.45; a can only move up, b either way.
		{"a can only go smaller", &member{c: 570.45}, &member{c: 570.45}, [2]float64{508.7, 570.45}, [2]float64{508.7, 731}, 1},
		{"b can only go smaller", &member{c: 570.45}, &member{c: 570.45}, [2]float64{508.7, 731}, [2]float64{508.7, 570.45}, -1},
		{"b can only go larger", &member{c: 570.45}, &member{c: 581.3}, [2]float64{508.7, 731}, [2]float64{581.3, 731}, 1},
		{"both free", &member{c: 100}, &member{c: 100}, [2]float64{80, 120}, [2]float64{80, 120}, 0},
		// From tight-gaps: the same narrow range on the same line.
		{"same narrow range", &member{c: 137.6}, &member{c: 137.6}, [2]float64{112.4, 137.6}, [2]float64{112.4, 137.6}, 0},
		{"fixed and free", &member{c: 10, fixed: true}, &member{c: 10}, [2]float64{10, 10}, [2]float64{0, 20}, 0},
	} {
		if got := reach(tc.a, tc.b, tc.sa, tc.sb); got != tc.want {
			t.Errorf("%s: reach = %d, want %d", tc.name, got, tc.want)
		}
		if got := reach(tc.b, tc.a, tc.sb, tc.sa); got != -tc.want {
			t.Errorf("%s, swapped: reach = %d, want %d", tc.name, got, -tc.want)
		}
	}
}
