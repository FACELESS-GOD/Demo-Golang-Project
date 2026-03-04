package Router

import (
	"github.com/FACELESS-GOD/Demo-Golang-Project.git/Package/Controller"
	Loggingmiddleware "github.com/FACELESS-GOD/Demo-Golang-Project.git/Package/LoggingMiddleWare"
	Recoverygmiddleware "github.com/FACELESS-GOD/Demo-Golang-Project.git/Package/RecoveryMiddleWare"
	"github.com/gin-gonic/gin"
)

type RouterStruct struct {
	Ctrl              *Controller.ControllerStruct
	Rt                *gin.Engine
	LoggerMiddleWare  Loggingmiddleware.LoggerMiddlewareStruct
	RecoverMiddleWare Recoverygmiddleware.RecoveryMiddlewareStruct
}

func Initalize(Ctrl *Controller.ControllerStruct) (RouterStruct, error) {
	loggerMiddleware, err := Loggingmiddleware.Initialize()
	router := RouterStruct{
		Ctrl: Ctrl,
		Rt:   gin.Default(),
	}
	if err != nil {
		return router, err
	}

	recoveryMiddleware, err := Recoverygmiddleware.Initialize()
	if err != nil {
		return router, err
	}

	router.LoggerMiddleWare = loggerMiddleware
	router.RecoverMiddleWare = recoveryMiddleware
	return router, nil
}

func (Router *RouterStruct) Route() {
	v1 := Router.Rt.Group("/v1")
	v1.Use(Router.LoggerMiddleWare.GinLogger())
	v1.Use(Router.RecoverMiddleWare.GinRecovery())
	v1.GET("/Name", Router.Ctrl.NameProcessor)
}

func (Router *RouterStruct) StartServer() {
	Router.Rt.Run(":8080")
}
