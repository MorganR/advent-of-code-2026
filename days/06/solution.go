// Package day06 solves https://adventofcode.com/2026/day/6.
package day06

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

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

type dists struct {
	minDist, maxDist atomic.Int32
}

func (ls *lights) computeDistance(distById []dists, start id) {
	bfsQueue := make([]bfsState, 0, 16)
	bfsQueue = append(bfsQueue, bfsState{start, 0})
	seen := make(map[id]struct{})
	seen[start] = struct{}{}
	for len(bfsQueue) != 0 {
		s := bfsQueue[0]
		bfsQueue = bfsQueue[1:len(bfsQueue)]

		dists := &distById[s.id]
		for {
			pMin := dists.minDist.Load()
			if pMin <= s.dist {
				break
			}

			if dists.minDist.CompareAndSwap(pMin, s.dist) {
				break
			}
		}

		for {
			pMax := dists.maxDist.Load()
			if pMax >= s.dist {
				break
			}

			if dists.maxDist.CompareAndSwap(pMax, s.dist) {
				break
			}
		}

		// Else keep searching the neighbours.
		for _, nId := range ls.byId[s.id].neighbourIds {
			if _, ok := seen[nId]; ok {
				continue
			}
			seen[nId] = struct{}{}
			bfsQueue = append(bfsQueue, bfsState{nId, s.dist + 1})
		}
	}
}

func (ls *lights) findMiddle() int {
	distById := make([]dists, ls.numLights())
	maxDist := int32(ls.numLights() + 1)
	minDist := int32(0)
	for i := 0; i < ls.numLights(); i++ {
		distById[i].maxDist.Store(minDist)
		distById[i].minDist.Store(maxDist)
	}

	// Compute the distance from each corner
	wg := sync.WaitGroup{}
	for _, cId := range ls.cornerIds {
		cId2 := cId
		wg.Go(func() { ls.computeDistance(distById, cId2) })
	}
	wg.Wait()

	// The middle is the light with the same distance from each corner.
	middleId := id(0)
	middleDistDiff := int32(ls.numLights())
	for ix := range distById {
		d := &distById[ix]
		distDiff := d.maxDist.Load() - d.minDist.Load()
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
