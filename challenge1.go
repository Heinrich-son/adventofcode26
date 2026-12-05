package main

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func challenge1() {
	idSlice := readFile("challenge1.txt", mapChallenge1)
	idMap := createMap(idSlice)
	mostCommonProduct := calcCommonIds(idMap)
	leastCommontProduct := calcLeastIds(idMap)
	fmt.Println(mostCommonProduct)
	fmt.Println(leastCommontProduct)
}

func mapChallenge1(content []byte) []int {
	NEWLINE := '\n'

	values := make([]int, 0, 100)
	for c := range strings.SplitSeq(string(content), string(NEWLINE)) {
		value, _ := strconv.Atoi(c)
		values = append(values, value)
	}

	return values
}

func createMap(ids []int) map[int]int {
	idMap := make(map[int]int, len(ids))

	slices.Sort(ids)

	for _, id := range ids {
		idMap[id] = idMap[id] + 1
	}

	return idMap
}

func calcCommonIds(idMap map[int]int) int {
	mostCommonIds := []int{0, 0, 0}
	for k, v := range idMap {
		for i := range 3 {
			if idMap[mostCommonIds[i]] < v {
				mostCommonIds[i] = k
				break
			}
		}
		slices.SortFunc(mostCommonIds, func(a, b int) int {
			return idMap[a] - idMap[b]
		})
	}

	return mostCommonIds[0] * mostCommonIds[1] * mostCommonIds[2]
}

func calcLeastIds(idMap map[int]int) int {
	leastCommonIds := slices.SortedFunc(maps.Keys(idMap), func(a, b int) int {
		return idMap[a] - idMap[b]
	})

	return leastCommonIds[0] * leastCommonIds[1] * leastCommonIds[2]
}
