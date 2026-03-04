package Model

import "errors"

// Process the Data
//
// Recieves a pointer as a parameter
func (Mdl *ModelStruct) Processor(Data *NameModel) error {
	if Data == nil || len(Data.Name) <= 0 {
		return errors.New("Name is empty.")
	} else {
		Data.Name = "Hi " + Data.Name
		return nil
	}
}
