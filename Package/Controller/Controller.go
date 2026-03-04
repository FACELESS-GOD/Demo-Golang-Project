package controller

import (
	"github.com/FACELESS-GOD/Demo-Golang-Project.git/Package/Model"
	"github.com/gin-gonic/gin"
)

type ControllerStruct struct {
	Mdl *Model.ModelStruct
}

// Initializer function
func Initialize(Mdl *Model.ModelStruct) (ControllerStruct, error) {
	ctrl := ControllerStruct{
		Mdl: Mdl,
	}
	return ctrl, nil
}

// Controller Function
//
// This function will be trigger on the "/Name" Route
func (Ctrl *ControllerStruct) NameProcessor(GinCtx *gin.Context) {
	bodyData := Model.NameModel{}
	err := GinCtx.BindJSON(&bodyData)
	if err != nil {
		Ctrl.CustomErrorResponse(GinCtx, err)
		return
	}

	currData := bodyData.Name

	err = Ctrl.ProcessData(&bodyData)

	if err != nil {
		Ctrl.CustomErrorResponse(GinCtx, err)
		return
	}

	if len(bodyData.Name) < len(currData) {
		Ctrl.StandardErrorResponse(GinCtx)
		return
	}

	GinCtx.JSON(200, bodyData)
	return
}
