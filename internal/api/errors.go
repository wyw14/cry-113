package api

import "errors"

func errNotFound(resource string) error {
	return errors.New(resource + " was not found")
}
