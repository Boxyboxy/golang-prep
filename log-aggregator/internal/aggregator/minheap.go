package aggregator

import (
	"container/heap"

	"github.com/didisg/log-aggregator/internal/model"
)

// eventMinHeap is a min-heap by (Timestamp, Source, Message) for stable-ish ordering.
// We include Source/Message as tie-breakers to keep deterministic output for equal timestamps.
type eventMinHeap []model.LogEvent

func (h eventMinHeap) Len() int { return len(h) }
func (h eventMinHeap) Less(i, j int) bool {
	ti := h[i].Timestamp
	tj := h[j].Timestamp
	if ti.Before(tj) {
		return true
	}
	if tj.Before(ti) {
		return false
	}
	if h[i].Source != h[j].Source {
		return h[i].Source < h[j].Source
	}
	return h[i].Message < h[j].Message
}
func (h eventMinHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *eventMinHeap) Push(x any) {
	*h = append(*h, x.(model.LogEvent))
}

func (h *eventMinHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

var _ heap.Interface = (*eventMinHeap)(nil)
