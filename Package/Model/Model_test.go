package Model

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

// Test Struct which will be initialised in the main test function.
type TestStruct struct {
	suite.Suite
}

// Main Test function which will initate the "TestStruct" struct
func TestModel(testingObj *testing.T) {
	suite.Run(testingObj, new(TestStruct))
}

// Test funct to test the initalizationModel function of the Model package
func (Ts *TestStruct) TestInitialize() {
	obj, err := InitializeModel()
	Ts.NotNil(obj, "Test Failed: func=TestInitialize msg=Null object recieved!.")
	Ts.Nil(err)
}

// Test funct to test the TestProcessor function of the Model package
func (Ts *TestStruct) TestProcessor() {
	testModel, err := InitializeModel()
	if err != nil {
		Ts.FailNowf("Test Failed: func=TestProcessor msg=%s", err.Error())
	}

	data := NameModel{
		Name: "",
	}

	err = testModel.Processor(&data)

	Ts.NotNilf(err, "Test Failed: func=TestProcessor msg=%s", err.Error())

	testName := "Mohit"

	data.Name = testName

	err = testModel.Processor(&data)

	Ts.Nil(err)

	Ts.NotEqual(len(testName) > len(data.Name), true, "Test Failed: func=TestProcessor msg=Incorrect data recieved.")
}
