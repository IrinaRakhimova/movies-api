package apperror

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("resource not found")
)

type AssociationError struct {
	Resource        string
	ResourceName    string
	RelatedResource string
	Count           int
}

func (e AssociationError) Error() string {
	related := e.RelatedResource
	if e.Count != 1 {
		related += "s"
	}

	return fmt.Sprintf(
		"cannot delete %s %q because it is associated with %d %s",
		e.Resource,
		e.ResourceName,
		e.Count,
		related,
	)
}
