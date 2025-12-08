package main

import (
	"fmt"
	"math"
	"sort"

	"github.com/nkdem/AOC/2025/utils"
)

type JunctionBox struct {
	X int
	Y int
	Z int
}

type UnionFind struct {
	parent []int
	size   []int
}

type Pair struct {
	i    int
	j    int
	dist float64
}

func NewUnionFind(n int) *UnionFind {
	parent := make([]int, n)
	size := make([]int, n)
	for i := 0; i < n; i++ {
		parent[i] = i
		size[i] = 1
	}
	return &UnionFind{parent, size}
}

func (uf *UnionFind) Find(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.Find(uf.parent[x])
	}
	return uf.parent[x]
}

func (uf *UnionFind) Union(x, y int) bool {
	rootX := uf.Find(x)
	rootY := uf.Find(y)

	if rootX == rootY {
		return false
	}

	if uf.size[rootX] < uf.size[rootY] {
		uf.parent[rootX] = rootY
		uf.size[rootY] += uf.size[rootX]
	} else {
		uf.parent[rootY] = rootX
		uf.size[rootX] += uf.size[rootY]
	}

	return true
}

func distance(j1, j2 JunctionBox) float64 {
	// euclidean distance
	dx := float64(j1.X - j2.X)
	dy := float64(j1.Y - j2.Y)
	dz := float64(j1.Z - j2.Z)
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

func part1(pairs []Pair, numJunctions int, numConnections int) int {
	uf := NewUnionFind(numJunctions)

	for i := 0; i < numConnections && i < len(pairs); i++ {
		pair := pairs[i]
		uf.Union(pair.i, pair.j)
	}

	circuitSizes := make(map[int]int)
	for i := range numJunctions {
		root := uf.Find(i)
		circuitSizes[root] = uf.size[root]
	}
	sizes := make([]int, 0, len(circuitSizes))
	for _, size := range circuitSizes {
		sizes = append(sizes, size)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(sizes)))

	return sizes[0] * sizes[1] * sizes[2]
}

func part2(pairs []Pair, numJunctions int, junctions []JunctionBox) int {
	uf := NewUnionFind(numJunctions)

	merges := 0
	var lastPair Pair

	for _, pair := range pairs {
		if uf.Union(pair.i, pair.j) {
			merges++
			lastPair = pair

			// once at n-1, all junctions are connected
			if merges == numJunctions-1 {
				break
			}
		}
	}

	return junctions[lastPair.i].X * junctions[lastPair.j].X
}

func main() {
	lines, err := utils.ReadLines("inputs/day8_input")
	junctions := []JunctionBox{}
	for _, line := range lines {
		junctionBox := JunctionBox{}
		fmt.Sscanf(line, "%d,%d,%d", &junctionBox.X, &junctionBox.Y, &junctionBox.Z)
		junctions = append(junctions, junctionBox)
	}

	fmt.Printf("There are %d junction boxes\n", len(junctions))
	if err != nil {
		panic(err)
	}

	pairs := []Pair{}
	for i := 0; i < len(junctions); i++ {
		for j := i + 1; j < len(junctions); j++ {
			pairs = append(pairs, Pair{i, j, distance(junctions[i], junctions[j])})
		}
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].dist < pairs[j].dist
	})

	// fmt.Println(pairs)

	fmt.Println("Part 1:", part1(pairs, len(junctions), 1000))
	fmt.Println("Part 2:", part2(pairs, len(junctions), junctions))
}
