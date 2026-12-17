package main

import (
	"math"
	"math/rand"
)

func spriteDefaults() Settings {
	return Settings{1, 11, .38, 1, 1.1, true, true, 1, 0, RGB{255, 255, 255}, RGB{255, 0, 110}, RGB{255, 255, 255}}
}

var spritePath []int

func keyDistance(a, b int) float64 {
	x, y := keys[a], keys[b]
	return math.Hypot(x.X+x.W/2-y.X-y.W/2, x.Y+x.H/2-y.Y-y.H/2)
}

func buildRoute(seed int64) []int {
	adj := make([][]int, len(keys))
	for i := range keys {
		for j := range keys {
			if i != j && keyDistance(i, j) <= 2.1 {
				adj[i] = append(adj[i], j)
			}
		}
	}
	rng := rand.New(rand.NewSource(seed))
	start := 0
	for i, k := range keys {
		if k.Name == "G" {
			start = i
			break
		}
	}
	path := []int{start}
	current := start
	for _, target := range append(rng.Perm(len(keys)), start) {
		if current == target {
			continue
		}
		prev := make([]int, len(keys))
		for i := range prev {
			prev[i] = -1
		}
		prev[current] = current
		queue := []int{current}
		for len(queue) > 0 && prev[target] < 0 {
			v := queue[0]
			queue = queue[1:]
			for _, i := range rng.Perm(len(adj[v])) {
				n := adj[v][i]
				if prev[n] < 0 {
					prev[n] = v
					queue = append(queue, n)
				}
			}
		}
		if prev[target] < 0 {
			panic("no route between keys")
		}
		rev := []int{}
		for v := target; v != current; v = prev[v] {
			rev = append(rev, v)
		}
		for i := len(rev) - 1; i >= 0; i-- {
			path = append(path, rev[i])
		}
		current = target
	}
	return path[:len(path)-1]
}

func spriteRoute() []int {
	if spritePath == nil {
		spritePath = buildRoute(43219)
	}
	return spritePath
}

func spriteFrame(t, reactionTime float64, s Settings, r []Ripple) [144]RGB {
	var out [144]RGB
	white := RGB{255, 255, 255}
	for _, k := range keys {
		out[k.LED] = scale(white, s.Brightness)
	}
	if !s.Solar {
		return out
	}
	path := spriteRoute()
	p := math.Mod(t/.65, float64(len(path)))
	if p < 0 {
		p += float64(len(path))
	}
	i := int(p)
	a, b := keys[path[i]].LED, keys[path[(i+1)%len(path)]].LED
	fraction := p - float64(i)
	f := 0.0
	if s.Reactive {
		glide := math.Max(.1, math.Min(.9, s.Travel))
		f = smooth((fraction - (1 - glide)) / glide)
	}
	color := blend(white, rotateHue(s.Blue, s.Hue), clamp(s.Width))
	out[a] = scale(blend(white, color, 1-f), s.Brightness)
	if f > 0 {
		out[b] = scale(blend(white, color, f), s.Brightness)
	}
	return out
}
