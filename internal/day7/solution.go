package day7

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Coord struct {
	X int
	Y int
}

type InstrType int

const (
	UNSET InstrType = iota
	EXACT
	BETWEEN
	OFFSET
)

func (this *Coord) String() string {
	return fmt.Sprintf("(%v, %v)", this.X, this.Y)
}

func (this InstrType) String() string {
	switch this {
	case UNSET:
		return "UNSET"
	case EXACT:
		return "EXACT"
	case BETWEEN:
		return "BETWEEN"
	case OFFSET:
		return "OFFSET"
	}

	return "UNKNOWN"
}

type Instr struct {
	Type    InstrType
	Key     string
	Data    Coord
	Between []string
	Parent  string
	Id      int
}

func ParseLine(line string) (Instr, error) {
	keySplit := strings.Split(line, "is")
	if len(keySplit) != 2 {
		return Instr{}, fmt.Errorf("line %v did not contains 'is'", line)
	}
	key := strings.TrimSpace(keySplit[0])
	instrText := strings.TrimSpace(keySplit[1])
	if instrText[:2] == "at" {
		// exact
		// get rid of "at "
		instrText = instrText[3:]
		coordSplit := strings.Split(instrText, ",")
		if len(coordSplit) != 2 {
			return Instr{}, fmt.Errorf("instr text for exact %v did not contains 2 items", instrText)
		}
		x, err := strconv.Atoi(coordSplit[0])
		if err != nil {
			return Instr{}, fmt.Errorf("failed to parse %v to integer", coordSplit[0])
		}
		y, err := strconv.Atoi(coordSplit[1])
		if err != nil {
			return Instr{}, fmt.Errorf("failed to parse %v to integer", coordSplit[1])
		}

		return Instr{
			Type: EXACT,
			Key:  key,
			Data: Coord{
				X: x,
				Y: y,
			},
		}, nil
	} else if instrText[:7] == "between" {
		// between
		// split by spaces
		spaceSplit := strings.Split(instrText, " ")
		if len(spaceSplit) != 4 {
			return Instr{}, fmt.Errorf("between line '%v' didn't have 4 items", instrText)
		}

		a := spaceSplit[1]
		b := spaceSplit[3]

		return Instr{
			Type:    BETWEEN,
			Key:     key,
			Between: []string{a, b},
		}, nil
	} else {
		// most likely an "OFFSET" type
		// check the middle word
		spaceSplit := strings.Split(instrText, " ")
		if len(spaceSplit) != 3 {
			return Instr{}, fmt.Errorf("not enough items in space split for expected offset type line=%v", line)
		}

		if spaceSplit[1] != "from" {
			return Instr{}, fmt.Errorf("unknown instr text - expected 'from' found %v", spaceSplit)
		}

		parentKey := spaceSplit[2]
		offsets := strings.Split(spaceSplit[0], ",")
		if len(offsets) != 2 {
			return Instr{}, fmt.Errorf("offsets not in correct format: %v", spaceSplit)
		}

		xOffset, err := strconv.Atoi(offsets[0])
		if err != nil {
			return Instr{}, fmt.Errorf("failed to parse %v to integer", offsets[0])
		}
		yOffset, err := strconv.Atoi(offsets[1])
		if err != nil {
			return Instr{}, fmt.Errorf("failed to parse %v to integer", offsets[1])
		}

		return Instr{
			Type: OFFSET,
			Key:  key,
			Data: Coord{
				X: xOffset,
				Y: yOffset,
			},
			Parent: parentKey,
		}, nil
	}

	// return Instr{}, fmt.Errorf("line '%v' fell through if statements!", line)
}

func ParseInput(input string) map[string][]Instr {
	result := make(map[string][]Instr)
	lines := strings.Split(input, "\n")
	instrId := 0
	for _, v := range lines {
		instr, err := ParseLine(v)
		if err != nil {
			fmt.Printf("failed to parse line: %v\n", v)
			continue
		}

		instr.Id = instrId
		instrId += 1

		if _, ok := result[instr.Key]; ok {
			result[instr.Key] = append(result[instr.Key], instr)
		} else {
			result[instr.Key] = []Instr{instr}
		}
	}

	return result
}

func trySetMem(mem map[string]Coord, key string, data Coord) {
	if _, ok := mem[key]; ok {
		fmt.Printf("failed to set mem for key=%v to value %v, existing value is %v\n", key, data, mem[key])
		// panic("mem was already set!")
		return
	}

	mem[key] = data
}

func FindLocation(mem map[string]Coord, key string, instr map[string][]Instr, visited map[int]bool) (Coord, bool) {
	if c, ok := mem[key]; ok {
		return c, true
	}

	is := instr[key]
	for _, i := range is {
		if visited[i.Id] {
			continue
		}

		switch i.Type {
		case EXACT:
			trySetMem(mem, key, i.Data)
			return i.Data, true
		case BETWEEN:
			visited[i.Id] = true
			left, found := FindLocation(mem, i.Between[0], instr, visited)
			if !found {
				continue
			}

			right, found := FindLocation(mem, i.Between[1], instr, visited)

			if !found {
				continue
			}

			visited[i.Id] = false
			result := Coord{
				X: (left.X + right.X) / 2,
				Y: (left.Y + right.Y) / 2,
			}
			trySetMem(mem, key, result)
			return result, true
		case OFFSET:
			visited[i.Id] = true
			og, found := FindLocation(mem, i.Parent, instr, visited)
			if !found {
				continue
			}

			visited[i.Id] = false
			result := Coord{
				X: og.X + i.Data.X,
				Y: og.Y + i.Data.Y,
			}
			trySetMem(mem, key, result)
			return result, true
		}
	}

	// normal means have failed
	// try args approach
	for k, ias := range instr {
		for _, v := range ias {

			if visited[v.Id] {
				continue
			}

			if v.Type == BETWEEN {
				if slices.Contains(v.Between, key) {
					// we are an arg, we need to try to find the key location
					visited[v.Id] = true
					keyLoc, found := FindLocation(mem, k, instr, visited)

					if !found {
						continue
					}

					otherArg := v.Between[0]

					if v.Between[0] == key {
						otherArg = v.Between[1]
					}

					// and the other arg location
					otherArgLoc, found := FindLocation(mem, otherArg, instr, visited)
					if !found {
						continue
					}

					visited[v.Id] = false

					return Coord{
						X: keyLoc.X*2 - otherArgLoc.X,
						Y: keyLoc.Y*2 - otherArgLoc.Y,
					}, true
				}
			}
			if v.Type == OFFSET && v.Parent == key {
				// we find the key main location
				visited[v.Id] = true
				keyLoc, found := FindLocation(mem, k, instr, visited)
				if !found {
					continue
				}
				visited[v.Id] = false

				return Coord{
					X: keyLoc.X - v.Data.X,
					Y: keyLoc.Y - v.Data.Y,
				}, true
			}
		}
	}

	fmt.Printf("failed to find coord for key %v, returning empty value\n", key)
	return Coord{}, false
}

func Solve(input string, search string) Coord {
	input = strings.TrimSpace(input)
	instructions := ParseInput(input)
	mem := make(map[string]Coord)
	result, found := FindLocation(mem,
		search, instructions, make(map[int]bool))

	fmt.Printf("computed mem %v\n", mem)
	if !found {
		fmt.Printf("failed to find result!\n")
		panic("error")
	}
	return result
}
