package day06

import (
	"os"
	"slices"
	"testing"

	"github.com/MorganR/advent-of-code-2026/internal/aoc"
	"github.com/MorganR/advent-of-code-2026/internal/aoctest"
)

// Expected answers for inputs/basic.txt. Tests skip while these are empty.
const (
	wantPart1 = "6"
)

//	1-- 2-- 3-- 4-- 5
//	|   |   |   |   |
//	6-- 7-- 8-- 9--10
//	|   |   |   |   |
//
// 11--12--13--14--15
//
//	|   |   |   |   |
//
// 16--17--18--19--20
//
//	|   |   |   |   |
//
// 21--22--23--24--25
const grid5x5Ordered = `1-2,6
2-3,7
3-4,8
4-5,9
5-10
6-7,11
7-8,12
8-9,13
9-10,14
10-15
11-12,16
12-13,17
13-14,18
14-15,19
15-20
16-17,21
17-18,22
18-19,23
19-20,24
20-25
21-22
22-23
23-24
24-25`

// 14-- 3--22-- 9--17
//
//	|   |   |   |   |
//	8--25--11-- 1--20
//	|   |   |   |   |
//
// 19-- 6-- 4--15--12
//
//	|   |   |   |   |
//	2--23--10--18-- 7
//	|   |   |   |   |
//
// 16-- 5--21--13--24
const grid5x5Scrambled = `10-18,21
14-3,8
17-20
6-4,23
21-13
8-25,19
15-12,18
3-22,25
18-7,13
11-1,4
16-5
25-11,6
4-15,10
9-17,1
2-23,16
20-12
13-24
22-9,11
19-6,2
7-24
1-20,15
5-21
23-10,5
12-7`

func TestParseLights5x5(t *testing.T) {
	cases := []struct {
		name  string
		input string
		grid  [5][5]int
	}{
		{
			name:  "ordered",
			input: grid5x5Ordered,
			grid: [5][5]int{
				{1, 2, 3, 4, 5},
				{6, 7, 8, 9, 10},
				{11, 12, 13, 14, 15},
				{16, 17, 18, 19, 20},
				{21, 22, 23, 24, 25},
			},
		},
		{
			name:  "scrambled",
			input: grid5x5Scrambled,
			grid: [5][5]int{
				{14, 3, 22, 9, 17},
				{8, 25, 11, 1, 20},
				{19, 6, 4, 15, 12},
				{2, 23, 10, 18, 7},
				{16, 5, 21, 13, 24},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ls, err := parseLights(tc.input)
			if err != nil {
				t.Fatalf("parseLights failed: %v", err)
			}

			if got := ls.numLights(); got != 25 {
				t.Fatalf("numLights() = %d, want 25", got)
			}
			if got := len(ls.idByValue); got != 25 {
				t.Fatalf("len(idByValue) = %d, want 25", got)
			}

			// Verify degree counts and bidirectional symmetry across all nodes.
			degreeCounts := make(map[int]int)
			for i, l := range ls.byId {
				lId := id(i)
				if mapped, ok := ls.idByValue[l.value]; !ok || mapped != lId {
					t.Errorf("idByValue[%d] = %d (ok=%v), want %d", l.value, mapped, ok, lId)
				}
				degreeCounts[len(l.neighbourIds)]++
				for _, nId := range l.neighbourIds {
					if !slices.Contains(ls.byId[nId].neighbourIds, lId) {
						t.Errorf("asymmetric edge: %d -> %d missing reverse edge", l.value, ls.byId[nId].value)
					}
				}
			}

			wantDegrees := map[int]int{2: 4, 3: 12, 4: 9}
			for deg, want := range wantDegrees {
				if degreeCounts[deg] != want {
					t.Errorf("degree %d count = %d, want %d", deg, degreeCounts[deg], want)
				}
			}
			if len(degreeCounts) != len(wantDegrees) {
				t.Errorf("unexpected degree distribution: got %v, want %v", degreeCounts, wantDegrees)
			}

			// Verify detected corners match the 4 grid corners.
			wantCorners := []int{tc.grid[0][0], tc.grid[0][4], tc.grid[4][0], tc.grid[4][4]}
			slices.Sort(wantCorners)
			gotCorners := make([]int, len(ls.cornerIds))
			for i, cId := range ls.cornerIds {
				gotCorners[i] = ls.byId[cId].value
			}
			slices.Sort(gotCorners)
			if !slices.Equal(gotCorners, wantCorners) {
				t.Errorf("corners = %v, want %v", gotCorners, wantCorners)
			}

			// Verify exact orthogonal neighbours for every cell in the 5x5 grid.
			dirs := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
			for r := range 5 {
				for c := range 5 {
					val := tc.grid[r][c]
					lId, ok := ls.idByValue[val]
					if !ok {
						t.Fatalf("missing light %d at (%d,%d)", val, r, c)
					}

					var wantNeighbours []int
					for _, d := range dirs {
						nr, nc := r+d[0], c+d[1]
						if nr >= 0 && nr < 5 && nc >= 0 && nc < 5 {
							wantNeighbours = append(wantNeighbours, tc.grid[nr][nc])
						}
					}
					slices.Sort(wantNeighbours)

					gotNeighbours := make([]int, len(ls.byId[lId].neighbourIds))
					for i, nId := range ls.byId[lId].neighbourIds {
						gotNeighbours[i] = ls.byId[nId].value
					}
					slices.Sort(gotNeighbours)

					if !slices.Equal(gotNeighbours, wantNeighbours) {
						t.Errorf("light %d at (%d,%d): neighbours = %v, want %v", val, r, c, gotNeighbours, wantNeighbours)
					}
				}
			}
		})
	}
}

func TestPart1(t *testing.T) {
	aoctest.CheckBasic(t, Part1, wantPart1)
	aoctest.Check(t, Part1, grid5x5Ordered, "13")
	aoctest.Check(t, Part1, grid5x5Scrambled, "4")
}

func TestFindCoordinates(t *testing.T) {
	input := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`
	ls, err := parseLights(input)
	if err != nil {
		t.Fatal("could not parse lights: ", err)
	}

	got, err := ls.findCoordinates(7, []Coord{
		{11, 20},
		{10, 22},
		{12, 20},
	})
	if err != nil {
		t.Fatal("err: ", err)
	}
	want := Coord{12, 22}
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func readUserInput(tb testing.TB) string {
	tb.Helper()
	b, err := os.ReadFile("inputs/user.txt")
	if err != nil {
		tb.Skipf("no inputs/user.txt: %v", err)
	}
	return aoc.Normalize(string(b))
}

func BenchmarkFindMiddle(b *testing.B) {
	input := readUserInput(b)
	ls, err := parseLights(input)
	if err != nil {
		b.Fatalf("parseLights: %v", err)
	}

	for b.Loop() {
		_ = ls.findMiddle()
	}
}

func BenchmarkPart1(b *testing.B) {
	input := readUserInput(b)

	for b.Loop() {
		if _, err := Part1(input); err != nil {
			b.Fatal(err)
		}
	}
}
