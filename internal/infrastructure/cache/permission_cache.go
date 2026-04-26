package cache

import (
	"sync"
)

type PermissionCache struct {
	mu   sync.RWMutex
	data map[uint]map[string]bool
}

func NewPermissionCache() *PermissionCache {
	return &PermissionCache{
		data: make(map[uint]map[string]bool),
	}
}

func (c *PermissionCache) Set(userID uint, perms []string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	m := make(map[string]bool)

	for _, p := range perms {
		m[p] = true
	}

	c.data[userID] = m
}

func (c *PermissionCache) Has(userID uint, permission string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	userPerms, ok := c.data[userID]
	if !ok {
		return false
	}

	return userPerms[permission]
}

func (c *PermissionCache) Replace(newData map[uint][]string) {

	c.mu.Lock()
	defer c.mu.Unlock()

	fresh := make(map[uint]map[string]bool)

	for userID, perms := range newData {
		p := make(map[string]bool)

		for _, val := range perms {
			p[val] = true
		}

		fresh[userID] = p
	}

	c.data = fresh
}
