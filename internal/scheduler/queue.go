package scheduler

import (
	"container/heap"
	"sync"
	"time"
)

// scheduleQueueItem represents an item in the schedule queue
type scheduleQueueItem struct {
	schedule *Schedule
	nextRun  time.Time
	index    int
}

// scheduleQueue is a priority queue for schedules
type scheduleQueue struct {
	items []*scheduleQueueItem
	mu    sync.RWMutex
	index map[string]*scheduleQueueItem // scheduleID -> item
}

// newScheduleQueue creates a new schedule queue
func newScheduleQueue() *scheduleQueue {
	sq := &scheduleQueue{
		items: make([]*scheduleQueueItem, 0),
		index: make(map[string]*scheduleQueueItem),
	}
	heap.Init(sq)
	return sq
}

// Len implements heap.Interface
func (sq *scheduleQueue) Len() int {
	return len(sq.items)
}

// Less implements heap.Interface
func (sq *scheduleQueue) Less(i, j int) bool {
	return sq.items[i].nextRun.Before(sq.items[j].nextRun)
}

// Swap implements heap.Interface
func (sq *scheduleQueue) Swap(i, j int) {
	sq.items[i], sq.items[j] = sq.items[j], sq.items[i]
	sq.items[i].index = i
	sq.items[j].index = j
}

// Push implements heap.Interface
func (sq *scheduleQueue) Push(x interface{}) {
	item := x.(*scheduleQueueItem)
	item.index = len(sq.items)
	sq.items = append(sq.items, item)
	sq.index[item.schedule.ID] = item
}

// Pop implements heap.Interface
func (sq *scheduleQueue) Pop() interface{} {
	old := sq.items
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	sq.items = old[0 : n-1]
	delete(sq.index, item.schedule.ID)
	return item
}

// Peek returns the next schedule without removing it (not thread-safe, use within lock)
func (sq *scheduleQueue) Peek() *scheduleQueueItem {
	if len(sq.items) == 0 {
		return nil
	}
	return sq.items[0]
}

// Remove removes a schedule from the queue by ID (not thread-safe, use within lock)
func (sq *scheduleQueue) Remove(scheduleID string) {
	item, exists := sq.index[scheduleID]
	if !exists {
		return
	}
	heap.Remove(sq, item.index)
}
