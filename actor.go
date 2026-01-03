package main

import (
	"time"

	"ergo.services/ergo/act"
	"ergo.services/ergo/gen"
)

type simpleApp struct {
}

func (app *simpleApp) Load(node gen.Node, args ...any) (gen.ApplicationSpec, error) {
	return gen.ApplicationSpec{
		Name:        "simple_app",
		Description: "Simple application",
		Mode:        gen.ApplicationModePermanent,
		Group:       []gen.ApplicationMemberSpec{{Name: "simple_app_actor", Factory: func() gen.ProcessBehavior { return &myActor{} }}},
		Depends:     gen.ApplicationDepends{Network: true},
	}, nil
}

func (app *simpleApp) Start(mode gen.ApplicationMode) {}
func (app *simpleApp) Terminate(reason error)         {}

type myActor struct {
	act.Actor
}

func (a *myActor) Init(args ...any) error {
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
					a.Send(gen.ProcessID{Node: node, Name: "simple_app_actor"}, "hello")
				}
			}
			a.SendAfter(a.PID(), "send_msg", time.Second*3)
		} else if str == "hello" {
			//a.Log().Info("hello from %s", from)
		}
	}
	return nil
}
