package Controller

import (
	"testing"

	"github.com/FACELESS-GOD/Demo-Golang-Project.git/Package/Model"
	"github.com/stretchr/testify/suite"
)

// Test Struct which will be initialised in the main test function.
type TestStruct struct {
	suite.Suite
	Ctrl ControllerStruct
}

// Main Test function which will initate the "TestStruct" struct
func TestModel(testingObj *testing.T) {
	suite.Run(testingObj, new(TestStruct))
}
func (Ts *TestStruct) SetupSuite() {
	mdl, err := Model.Initialize()
	if err != nil {
		Ts.FailNowf("Test Failed: func=SetupSuite msg=%s", err.Error())
	}
	ctrl, err := Initialize(&mdl)

	if err != nil {
		Ts.FailNowf("Test Failed: func=SetupSuite msg=%s", err.Error())
	}

	Ts.Ctrl = ctrl

}

func (Ts *TestStruct) TestInitialize() {
	mdl, err := Model.Initialize()
	if err != nil {
		Ts.FailNowf("Test Failed: func=TestInitialize msg=%s", err.Error())
	}
	obj, err := Initialize(&mdl)
	Ts.NotNil(obj, "Test Failed: func=TestInitialize msg=Null object recieved!.")
	Ts.Nil(err)
}

func (Ts *TestStruct) TestProcessData() {
	test := Model.NameModel{Name: "M"}
	err := Ts.Ctrl.processData(&test)
	if err != nil {
		Ts.FailNowf("Test Failed: func=TestProcessData msg=%s", err.Error())
	}
	Ts.Equal(len(test.Name) > 1, true, "Test Failed: func=TestProcessData msg=Invalid Data")
}
