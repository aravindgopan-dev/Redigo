package eviction

import (
	"container/list"
)

type Manager struct {
	list   *list.List
	items  map[string]*list.Element
	policy string
}

func New(policy string) *Manager {
	return &Manager{
		list:   list.New(),
		items:  make(map[string]*list.Element),
		policy: policy,
	}
}

func (m *Manager) Add(key string) {
	if m.policy == "allkeys-random" {
		return
	}

	if _, exists := m.items[key]; exists {
		m.Access(key)
	} else {

		el := m.list.PushFront(key)
		m.items[key] = el
	}
}

func (m *Manager) Access(key string) {
	if m.policy == "allkeys-lru" {
		if el, exists := m.items[key]; exists {
			m.list.MoveToFront(el)
		}
	}
}

func (m *Manager) Remove(key string) {
	if el, exists := m.items[key]; exists {
		m.list.Remove(el)
		delete(m.items, key)
	}
}

func (m *Manager) PopEvict() string {
	if m.policy == "allkeys-random" {
		return ""
	}

	el := m.list.Back()
	if el != nil {
		key := el.Value.(string)
		m.Remove(key)
		return key
	}
	return ""
}
