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

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		name := fmt.Sprintf("node%d@localhost", i)
		go func() {
			defer wg.Done()
			_, err := startNode(name)
			if err != nil {
				fmt.Println(err)
				panic(err)
			}
		}()
	}
	wg.Wait()
	time.Sleep(time.Hour)
}

var cluster = reg.NewCluster()

func startNode(nodeName string) (gen.Node, error) {
	var options gen.NodeOptions

	options.Network.Registrar = reg.CreateWithCluster(cluster)

	options.Network.Acceptors = []gen.AcceptorOptions{{Host: "0.0.0.0", TCP: "tcp"}}
	options.Network.Cookie = "simple-app-cookie"
	options.Network.InsecureSkipVerify = true
	options.Applications = []gen.ApplicationBehavior{
		&simpleApp{},
	}
	options.Log.Level = gen.LogLevelTrace
	node, err := ergo.StartNode(gen.Atom(nodeName), options)
	if err != nil {
		return nil, err
	}
	return node, nil
}
