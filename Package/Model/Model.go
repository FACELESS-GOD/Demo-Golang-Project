package Model

type NameModel struct {
	Name string `json:"Name" binding:"required"`
}

type ModelStruct struct {
}

// Initializer function
func Initialize() (ModelStruct, error) {
	mdl := ModelStruct{}
	return mdl, nil
}
