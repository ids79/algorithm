package simple

import (
	"container/heap"
	"sync"
)

type item struct {
	id       string
	priority int
	seq      uint64
	index    int
	removed  bool
}

type itemHeap []*item

func (h itemHeap) Len() int { return len(h) }
func (h itemHeap) Less(i, j int) bool {
	if h[i].priority != h[j].priority {
		return h[i].priority > h[j].priority // max-heap
	}
	return h[i].seq < h[j].seq // FIFO при равных приоритетах
}
func (h itemHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}
func (h *itemHeap) Push(x any) {
	it := x.(*item)
	it.index = len(*h)
	*h = append(*h, it)
}
func (h *itemHeap) Pop() any {
	old := *h
	n := len(old)
	it := old[n-1]
	old[n-1] = nil
	it.index = -1
	*h = old[:n-1]
	return it
}

type Scheduler struct {
	mu  sync.Mutex
	h   itemHeap
	m   map[string]*item
	seq uint64
}

func NewScheduler() *Scheduler {
	return &Scheduler{m: make(map[string]*item)}
}

func (s *Scheduler) Add(id string, priority int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.m[id]; exists {
		return // либо паника — зависит от контракта
	}
	s.seq++
	it := &item{id: id, priority: priority, seq: s.seq}
	s.m[id] = it
	heap.Push(&s.h, it)
}

func (s *Scheduler) Pop() (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for s.h.Len() > 0 {
		it := heap.Pop(&s.h).(*item)
		if it.removed {
			continue
		}
		delete(s.m, it.id)
		return it.id, true
	}
	return "", false
}

func (s *Scheduler) Remove(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.m[id]
	if !ok {
		return false
	}
	delete(s.m, id)
	it.removed = true
	heap.Remove(&s.h, it.index)
	return true
}

func (s *Scheduler) Update(id string, newPriority int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.m[id]
	if !ok {
		return false
	}
	it.priority = newPriority
	heap.Fix(&s.h, it.index)
	return true
}
