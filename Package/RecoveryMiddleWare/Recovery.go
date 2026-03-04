package Recoverygmiddleware

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

type RecoveryMiddlewareStruct struct{}

func Initialize() (RecoveryMiddlewareStruct, error) {
	return RecoveryMiddlewareStruct{}, nil
}

func (Logger *RecoveryMiddlewareStruct) GinRecovery() gin.HandlerFunc {
	return func(GinCtx *gin.Context) {
		defer func() {
			if err := recover(); err != nil {

				fmt.Printf("Panic occurred: %v\n", err)

				GinCtx.JSON(500, gin.H{
					"code":    500,
					"message": "Internal Server Error",
					"error":   fmt.Sprintf("%v", err),
				})
				GinCtx.Abort()
			}
		}()
		GinCtx.Next()
	}
}
