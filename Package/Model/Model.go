package Model

type NameModel struct {
	Name string
}

type ModelStruct struct {
}

func InitializeModel() (ModelStruct, error) {
	return ModelStruct{}, nil
}
