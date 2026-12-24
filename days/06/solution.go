// Package day06 solves https://adventofcode.com/2026/day/6.
package day06

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/MorganR/advent-of-code-2026/internal/aoc"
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

type bfsState struct {
	id   id
	dist int32
}

func (ls *lights) computeDistance(distById []int32, start id, maxDistance int32) {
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
	side := int32(math.Round(math.Sqrt(float64(ls.numLights()))))
	width, height := side, side
	maxDistance := width/2 + height/2

	distsByCorner := make([][]int32, len(ls.cornerIds))
	for i := range distsByCorner {
		cornerDists := make([]int32, ls.numLights())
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
	middleDistDiff := int32(ls.numLights())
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
	return nil, aoc.ErrNotImplemented
}
