package Controller

import (
	"errors"
	"net/http"

	"github.com/FACELESS-GOD/Demo-Golang-Project.git/Package/Model"
	"github.com/gin-gonic/gin"
)

// This function will be the one that will call the respective functions in the model
//
// The Model function "Processor" will update the underlyting object directly or return err
func (Ctrl *ControllerStruct) processData(Data *Model.NameModel) error {
	if Data == nil {
		return errors.New("Invalid Data!")
	}
	err := Ctrl.Mdl.Processor(Data)

	if err != nil {
		return err
	}
	return nil
}

// This will prepare the gin to throw a generic response
//
// It will add two parameter in header
// 1) Errors - List of Errors
// 2) IsAnyError - Boolean to show whether the error is occured or not
func (Ctrl *ControllerStruct) standardErrorResponse(GinCtx *gin.Context) {
	if GinCtx == nil {
		panic("Error Occured with gin Object!")
	}
	header := gin.H{
		"Errors":     []string{"Invalid data has Recieved"},
		"IsAnyError": true,
	}

	GinCtx.JSON(http.StatusBadRequest, header)
}

// This will prepare the gin to throw a Custom response
//
// It will add two parameter in header
// 1) Errors - List of Errors
// 2) IsAnyError - Boolean to show whether the error is occured or not
func (Ctrl *ControllerStruct) customErrorResponse(GinCtx *gin.Context, args ...interface{}) {
	if GinCtx == nil {
		panic("Error Occured with gin Object!")
	}

	header := gin.H{
		"Errors":     Ctrl.messageFromMsgAndArgs(args...),
		"IsAnyError": true,
	}

	GinCtx.JSON(http.StatusBadRequest, header)
}

// This function will convert all the errors in to array of strings
func (Ctrl *ControllerStruct) messageFromMsgAndArgs(msgAndArgs ...interface{}) []string {
	if len(msgAndArgs) == 0 || msgAndArgs == nil {
		return []string{}
	}
	if len(msgAndArgs) == 1 {
		msg := msgAndArgs[0]

		if msgAsError, ok := msg.(error); ok {
			return []string{msgAsError.Error()}
		}

		return []string{"Error has occured"}
	}
	if len(msgAndArgs) > 1 {
		strArr := []string{}
		for i := 0; i < len(msgAndArgs); i++ {
			msg := msgAndArgs[i]
			if msgAsError, ok := msg.(error); ok {
				strArr = append(strArr, msgAsError.Error())
			} else {
				strArr = append(strArr, "Error has occured")
			}
		}
		return strArr
	}
	return []string{"Error has occured"}
}
