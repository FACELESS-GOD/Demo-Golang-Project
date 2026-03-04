package Loggingmiddleware

import (
	"log"

	"github.com/gin-gonic/gin"
)

type LoggerMiddlewareStruct struct{}

func Initialize() (LoggerMiddlewareStruct, error) {
	return LoggerMiddlewareStruct{}, nil
}

func (Logger *LoggerMiddlewareStruct) GinLogger() gin.HandlerFunc {
	return func(GinCtx *gin.Context) {
		log.Print(GinCtx.Request.Body)
		GinCtx.Next()
	}
}
