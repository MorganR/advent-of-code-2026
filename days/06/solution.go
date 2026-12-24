// Package day06 solves https://adventofcode.com/2026/day/6.
package day06

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
)

type id int

type light struct {
	value        int
	neighbourIds []id
}

type connection struct {
	value      int
	neighbours []int
}

type lights struct {
	idByValue map[int]id
	byId      []light
	cornerIds []id
}

func (ls lights) numLights() int {
	return len(ls.byId)
}

func (ls *lights) insertOrGetId(value int) id {
	if vId, ok := ls.idByValue[value]; ok {
		return vId
	}
	nextId := id(len(ls.byId))
	ls.byId = append(ls.byId, light{value, make([]id, 0, 4)})
	ls.idByValue[value] = nextId
	return nextId
}

func (ls *lights) insertConnection(c connection) {
	vId := ls.insertOrGetId(c.value)
	for _, nValue := range c.neighbours {
		nId := ls.insertOrGetId(nValue)
		vLight := &ls.byId[vId]
		vLight.neighbourIds = append(vLight.neighbourIds, nId)
		ls.byId[nId].neighbourIds = append(ls.byId[nId].neighbourIds, vId)
	}
}

func (ls *lights) findCorners() {
	for lId, l := range ls.byId {
		if len(l.neighbourIds) == 2 {
			ls.cornerIds = append(ls.cornerIds, id(lId))
		}
	}
}

func (ls *lights) sideLen() int {
	return int(math.Round(math.Sqrt(float64(ls.numLights()))))
}

type bfsState struct {
	id   id
	dist int
}

func (ls *lights) computeDistance(distById []int, start id, maxDistance int) {
	bfsQueue := make([]bfsState, 0, 16)
	bfsQueue = append(bfsQueue, bfsState{start, 0})
	seen := make(map[id]struct{})
	seen[start] = struct{}{}
	for len(bfsQueue) != 0 {
		s := bfsQueue[0]
		bfsQueue = bfsQueue[1:len(bfsQueue)]

		distById[s.id] = s.dist

		// Else keep searching the neighbours.
		nDist := s.dist + 1
		if nDist > maxDistance {
			continue
		}
		for _, nId := range ls.byId[s.id].neighbourIds {
			if _, ok := seen[nId]; ok {
				continue
			}
			seen[nId] = struct{}{}
			bfsQueue = append(bfsQueue, bfsState{nId, nDist})
		}
	}
}

func (ls *lights) findMiddle() int {
	side := ls.sideLen()
	width, height := side, side
	maxDistance := width/2 + height/2

	distsByCorner := make([][]int, len(ls.cornerIds))
	for i := range distsByCorner {
		cornerDists := make([]int, ls.numLights())
		for j := range cornerDists {
			cornerDists[j] = -1
		}
		distsByCorner[i] = cornerDists
	}

	// Compute the distance from each corner
	wg := sync.WaitGroup{}
	for i, cId := range ls.cornerIds {
		cornerDists := distsByCorner[i]
		cId2 := cId
		wg.Go(func() { ls.computeDistance(cornerDists, cId2, maxDistance) })
	}
	wg.Wait()

	// The middle is the light with the same distance from each corner.
	middleId := id(0)
	middleDistDiff := ls.numLights()
	for ix := range ls.numLights() {
		minD := distsByCorner[0][ix]
		if minD < 0 {
			continue
		}
		maxD := minD
		reachedAll := true
		for _, d := range distsByCorner[1:] {
			v := d[ix]
			if v < 0 {
				reachedAll = false
				break
			}
			if v < minD {
				minD = v
			}
			if v > maxD {
				maxD = v
			}
		}
		if !reachedAll {
			continue
		}
		distDiff := maxD - minD
		if distDiff < middleDistDiff {
			middleDistDiff = distDiff
			middleId = id(ix)
		}
	}

	return ls.byId[middleId].value
}

type Coord struct {
	row, col int
}

func (c Coord) String() string {
	return fmt.Sprintf("%v,%v", c.row, c.col)
}

func (c Coord) add(o Coord) Coord {
	return Coord{c.row + o.row, c.col + o.col}
}

func (c Coord) Compare(o Coord) int {
	return cmp.Or(
		cmp.Compare(c.row, o.row),
		cmp.Compare(c.col, o.col),
	)
}

func findPointsOnRing(centre Coord, dist int) []Coord {
	r := make([]Coord, 0, 1)

	for dr := 0; dr <= dist; dr++ {
		dc := dist - dr

		r = append(r, centre.add(Coord{dr, dc}))
		if dc > 0 {
			r = append(r, centre.add(Coord{dr, -dc}))
		}
		if dr > 0 {
			r = append(r, centre.add(Coord{-dr, dc}))
			if dc > 0 {
				r = append(r, centre.add(Coord{-dr, -dc}))
			}
		}
	}

	slices.SortFunc(r, Coord.Compare)
	return r
}

func (ls *lights) findCoordinates(value int, knownCoords []Coord) (Coord, error) {
	if len(knownCoords) != 3 {
		return Coord{}, errors.New(fmt.Sprintf("expected 3 coords, received %v", len(knownCoords)))
	}
	knownIds := []id{ls.idByValue[1], ls.idByValue[2], ls.idByValue[3]}

	var vId id
	var ok bool
	if vId, ok = ls.idByValue[value]; !ok {
		return Coord{}, errors.New(fmt.Sprintf("unknown value %v", value))
	}
	distById := make([]int, ls.numLights())
	sideLen := ls.sideLen()
	ls.computeDistance(distById, vId, sideLen*2)

	ringsByIx := map[int][]Coord{}
	for ix, c := range knownCoords {
		kId := knownIds[ix]
		ringsByIx[ix] = findPointsOnRing(c, distById[kId])
	}

	iter2 := 0
	iter3 := 0
	r1 := ringsByIx[0]
	r2 := ringsByIx[1]
	r3 := ringsByIx[2]
	var c1, c2, c3 Coord
	for iter1 := 0; iter1 < len(r1); iter1++ {
		c1 = r1[iter1]
		c2 = r2[iter2]
		for c2.Compare(c1) < 0 {
			iter2++
			if iter2 >= len(r2) {
				return Coord{}, errors.New("no intersection found")
			}
			c2 = r2[iter2]
		}
		if c2 != c1 {
			continue
		}
		c3 = r3[iter3]
		for c3.Compare(c1) < 0 {
			iter3++
			if iter3 >= len(r3) {
				return Coord{}, errors.New("no intersection found")
			}
			c3 = r3[iter3]
		}
		if c3 == c1 {
			return c1, nil
		}
	}
	return Coord{}, errors.New("no intersection found")
}

func parseConnection(line string) (connection, error) {
	source, dests, found := strings.Cut(line, "-")
	if !found {
		return connection{}, errors.New(fmt.Sprintf("no '-' in line %q", line))
	}

	v, err := strconv.Atoi(source)
	if err != nil {
		return connection{}, errors.New(err.Error() + "; could not read source")
	}

	neighbours := make([]int, 0, 4)
	for dStr := range strings.SplitSeq(dests, ",") {
		d, err := strconv.Atoi(dStr)
		if err != nil {
			return connection{}, errors.New(err.Error() + "; could not read destination")
		}
		neighbours = append(neighbours, d)
	}

	return connection{
		v,
		neighbours,
	}, nil
}

func parseLights(input string) (lights, error) {
	idByValue := make(map[int]id)
	byId := make([]light, 0, 4)
	cornerIds := make([]id, 0, 4)
	lights := lights{
		idByValue,
		byId,
		cornerIds,
	}
	for line := range strings.Lines(input) {
		c, err := parseConnection(strings.TrimSpace(line))
		if err != nil {
			return lights, errors.New(fmt.Sprintf("%q; reading line %q", err.Error(), line))
		}

		lights.insertConnection(c)
	}

	lights.findCorners()
	return lights, nil
}

func Part1(input string) (any, error) {
	lights, err := parseLights(input)
	if err != nil {
		return nil, err
	}

	return lights.findMiddle(), nil
}

func Part2(input string) (any, error) {
	lights, err := parseLights(input)
	if err != nil {
		return nil, err
	}

	return lights.findCoordinates(2026, []Coord{
		Coord{47, 30},
		Coord{29, 59},
		Coord{56, 35},
	})
}
