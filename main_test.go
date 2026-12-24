package main

import "testing"

func TestSecondChanceSurvivesScan(t *testing.T) {
	var stream []request
	// A second hit after the hand clears key 1 earns another pass.
	for _, key := range []int{1, 2, 3, 1, 4, 1, 5, 6, 7, 1} {
		stream = append(stream, request{key, true})
	}
	if replay(stream, 3, false).Origin != 8 || replay(stream, 3, true).Origin != 7 {
		t.Fatal("wrong eviction sequence")
	}
}

func TestReaderLabelNeverChangesEviction(t *testing.T) {
	stream := trace(1000, 5, false)
	initial := replay(stream, 128, true)
	for i := range stream {
		stream[i].reader = false
	}
	if got := replay(stream, 128, true); got.Origin != initial.Origin || got.ReaderHits != 0 {
		t.Fatal(got)
	}
}
