// Scan Cache replays the same request stream through LRU and SIEVE.
package main

import (
	"container/list"
	"encoding/json"
	"log"
	"math/rand"
	"os"
)

type request struct {
	key    int
	reader bool
}
type object struct {
	key     int
	visited bool
}
type Result struct{ ReaderHits, Origin, Requests int }

func replay(stream []request, capacity int, sieve bool) Result {
	if capacity < 1 {
		panic("positive capacity required")
	}
	var queue list.List
	items := make(map[int]*list.Element)
	var hand *list.Element
	stats := Result{Requests: len(stream)}
	for _, r := range stream {
		if found := items[r.key]; found != nil {
			if r.reader {
				stats.ReaderHits++
			}
			if sieve {
				found.Value.(*object).visited = true
			} else {
				queue.MoveToFront(found)
			}
			continue
		}
		stats.Origin++
		if queue.Len() == capacity {
			victim := queue.Back()
			if sieve {
				for {
					if hand == nil {
						hand = queue.Back()
					}
					victim = hand
					hand = hand.Prev()
					entry := victim.Value.(*object)
					if !entry.visited {
						break
					}
					entry.visited = false
				}
			}
			delete(items, victim.Value.(*object).key)
			queue.Remove(victim)
		}
		items[r.key] = queue.PushFront(&object{key: r.key})
	}
	return stats
}

func trace(readers, automatedPerTen int, repeat bool) []request {
	rng := rand.New(rand.NewSource(728))
	var stream []request
	scan := 0
	for i := 0; i < readers; i++ {
		key := rng.Intn(48)
		if rng.Intn(5) == 0 {
			key = 48 + rng.Intn(2000)
		}
		stream = append(stream, request{key, true})
		if i%10 < automatedPerTen {
			page := scan
			if repeat {
				page %= 12
			}
			stream = append(stream, request{3000 + page, false})
			scan++
		}
	}
	return stream
}

type Trial struct {
	PerTen     int
	Repeat     bool
	LRU, Sieve Result
}

func main() {
	var trials []Trial
	for _, repeat := range []bool{false, true} {
		for rate := 0; rate <= 10; rate++ {
			stream := trace(50000, rate, repeat)
			trials = append(trials, Trial{rate, repeat, replay(stream, 128, false), replay(stream, 128, true)})
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(trials); err != nil {
		log.Fatal(err)
	}
}
