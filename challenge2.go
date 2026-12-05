package main

import (
	"fmt"
	"slices"
)

func challenge2() {
	path := readFile("challenge2.txt", mapChallenge2)

	distance := walkRobot(path)
	fmt.Println(distance)

	rearrangedPath := rearrangePath(path)
	longDistance := walkRobot(rearrangedPath)
	fmt.Println(longDistance)
}

func mapChallenge2(content []byte) []rune {
	return []rune(string(content))
}

type Waypoint int

const (
	r Waypoint = iota
	o
	y
	g
	b
	v
)

func walkRobot(path []rune) int {
	waypoint := map[rune]Waypoint{
		'r': r,
		'o': o,
		'y': y,
		'g': g,
		'b': b,
		'v': v,
	}

	distance := 0

	for _, p := range path {
		currentWaypoint := Waypoint(distance % 6)
		nextWaypoint := waypoint[p]

		d := int(nextWaypoint) - int(currentWaypoint)
		d = positiveMod(d, 6)
		if d == 0 {
			d = 6
		}

		distance += int(d)
	}

	return distance
}

func positiveMod(a, b int) int {
	return (a%b + b) % b
}

func rearrangePath(path []rune) []rune {
	sort := map[rune]int{
		'r': 0,
		'o': 5,
		'y': 4,
		'g': 3,
		'b': 2,
		'v': 1,
	}

	slices.SortFunc(path, func(a, b rune) int {
		ia := sort[a]
		ib := sort[b]

		return ia - ib
	})

	fmt.Println(string(path))
	return path
}
