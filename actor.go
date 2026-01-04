package main

import (
	"sync"
	"sync/atomic"
	"time"

	"ergo.services/ergo/act"
	"ergo.services/ergo/gen"
)

var next_number atomic.Int64

var global = new(sync.Map)

type simpleApp struct {
	numbers *sync.Map
}

func (app *simpleApp) Load(node gen.Node, args ...any) (gen.ApplicationSpec, error) {
	return gen.ApplicationSpec{
		Name:        "simple_app",
		Description: "Simple application",
		Mode:        gen.ApplicationModePermanent,
		Group:       []gen.ApplicationMemberSpec{{Name: "simple_app_actor", Factory: func() gen.ProcessBehavior { return &myActor{numbers: app.numbers} }}},
		Depends:     gen.ApplicationDepends{Network: true},
	}, nil
}

func (app *simpleApp) Start(mode gen.ApplicationMode) {}
func (app *simpleApp) Terminate(reason error)         {}

type myActor struct {
	act.Actor
	numbers   *sync.Map
	my_number int64
}

func (a *myActor) Init(args ...any) error {
	a.my_number = next_number.Add(1)
	global.Store(a.Node().Name(), a.my_number)
	a.numbers.Store(a.Node().Name(), a.my_number)
	a.Send(a.PID(), "send_msg")
	return nil
}

func (a *myActor) HandleMessage(from gen.PID, message any) error {
	switch str := message.(type) {
	case string:
		if str == "send_msg" {
			registrar, _ := a.Node().Network().Registrar()
			nodes, _ := registrar.Nodes()
			for _, node := range nodes {
				if node != a.Node().Name() {
					a.Send(gen.ProcessID{Node: node, Name: "simple_app_actor"}, a.my_number)
				}
			}
			a.SendAfter(a.PID(), "send_msg", time.Second*3)
		}
	case int64:
		a.numbers.Store(from.Node, str)
	}
	return nil
}
