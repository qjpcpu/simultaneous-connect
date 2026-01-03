package registrar

import (
	"sync"

	"ergo.services/ergo/gen"
)

func NewCluster() *Cluster {
	return &Cluster{
		routes: make(map[gen.Atom][]gen.Route),
	}
}

type Cluster struct {
	mu     sync.RWMutex
	routes map[gen.Atom][]gen.Route
	nodes  []gen.Atom
}

func (c *Cluster) GetRoutes(node gen.Atom) []gen.Route {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.routes[node]
}

func (c *Cluster) GetNodes() []gen.Atom {
	c.mu.RLock()
	defer c.mu.RUnlock()
	arr := make([]gen.Atom, len(c.nodes))
	copy(arr, c.nodes)
	return arr
}

func (c *Cluster) AddRoutes(node gen.Atom, routes []gen.Route, onEvent func(any)) {
	if node == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.routes[node]; ok {
		return
	}
	c.routes[node] = routes
	c.nodes = append(c.nodes, node)
}

func (c *Cluster) RemoveNode(node gen.Atom) {
	if node == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.routes[node]; !ok {
		return
	}
	delete(c.routes, node)
	for i, n := range c.nodes {
		if n == node {
			c.nodes = append(c.nodes[:i], c.nodes[i+1:]...)
			break
		}
	}

}
