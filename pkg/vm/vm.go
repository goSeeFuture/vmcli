package vm

import "errors"

// Validate checks if the instance has required fields
func (i *Instance) Validate() error {
	if i.Name == "" {
		return errors.New("name required")
	}
	if i.Image == "" {
		return errors.New("image required")
	}
	return nil
}
