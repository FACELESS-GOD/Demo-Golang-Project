package main

import (
	"github.com/FACELESS-GOD/Demo-Golang-Project.git/Package/Controller"
	"github.com/FACELESS-GOD/Demo-Golang-Project.git/Package/Model"
	"github.com/FACELESS-GOD/Demo-Golang-Project.git/Package/Router"
)

func main() {
	mdl, err := Model.Initialize()
	if err != nil {
		panic(err)
	}
	ctrl, err := Controller.Initialize(&mdl)
	if err != nil {
		panic(err)
	}
	router, err := Router.Initalize(&ctrl)
	if err != nil {
		panic(err)
	}

	router.Route()
	router.StartServer()
}
