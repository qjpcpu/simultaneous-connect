package main

import (
	"fmt"
	reg "simultaneous-connect/registrar"
	"sync"
	"time"

	"ergo.services/ergo"
	"ergo.services/ergo/gen"
)

func main() {
	var nodes []*Node
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i := 0; i < 100; i++ {
		wg.Add(1)
		name := fmt.Sprintf("node%d@localhost", i)
		go func() {
			defer wg.Done()
			node, err := startNode(name)
			if err != nil {
				fmt.Println(err)
				panic(err)
			}
			mu.Lock()
			nodes = append(nodes, node)
			mu.Unlock()
		}()
	}
	wg.Wait()
	for {
		time.Sleep(time.Second * 5)
		var converge bool = true
		for _, node := range nodes {
			if !isEqual(global, node.Num) {
				fmt.Printf("======node %v has not yet converged======\n", node.Name())
				converge = false
				break
			}
		}
		if converge {
			fmt.Println("======converge======")
			break
		}
	}
}

func isEqual(num1, num2 *sync.Map) bool {
	var equal = true
	num1.Range(func(key, value any) bool {
		if v, ok := num2.Load(key); ok {
			if num, ok := v.(int64); ok {
				if num != value.(int64) {
					equal = false
					return false
				}
			} else {
				equal = false
				return false
			}
		} else {
			equal = false
			return false
		}
		return true
	})
	return equal
}

var cluster = reg.NewCluster()

func startNode(nodeName string) (*Node, error) {
	num := new(sync.Map)
	var options gen.NodeOptions

	options.Network.Registrar = reg.CreateWithCluster(cluster)

	options.Network.Acceptors = []gen.AcceptorOptions{{Host: "0.0.0.0", TCP: "tcp"}}
	options.Network.Cookie = "simple-app-cookie"
	options.Network.InsecureSkipVerify = true
	options.Applications = []gen.ApplicationBehavior{
		&simpleApp{numbers: num},
	}
	options.Log.Level = gen.LogLevelTrace
	node, err := ergo.StartNode(gen.Atom(nodeName), options)
	if err != nil {
		return nil, err
	}
	return &Node{Node: node, Num: num}, nil
}

type Node struct {
	gen.Node
	Num *sync.Map
}
