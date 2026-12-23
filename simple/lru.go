package simple

import (
	"container/list"
	"sync"
)

type Key string

type Cache interface {
	Set(key Key, value any) bool
	Get(key Key) (any, bool)
}

type LruCache struct {
	sync.Mutex
	cap   int
	list  *list.List
	items map[Key]*list.Element
}

type Item struct {
	key   Key
	value any
}

func LruNew(cap int) Cache {
	return &LruCache{
		cap:   cap,
		list:  list.New(),
		items: make(map[Key]*list.Element, cap),
	}
}

func (c *LruCache) Get(key Key) (any, bool) {
	c.Lock()
	defer c.Unlock()
	item, isItem := c.items[key]
	if isItem {
		c.list.MoveToFront(item)
		return item.Value.(Item).value, true
	}
	return nil, false
}

func (c *LruCache) Set(key Key, value any) bool {
	c.Lock()
	defer c.Unlock()
	item, isItem := c.items[key]
	if !isItem {
		if c.list.Len() == c.cap {
			item := c.list.Back()
			delete(c.items, item.Value.(Item).key)
			c.list.Remove(item)
		}
		item := c.list.PushFront(Item{key, value})
		c.items[key] = item
	} else {
		c.list.MoveToFront(item)
		item.Value = Item{key, value}
	}
	return isItem
}
