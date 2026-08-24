package handler

import (
	"fmt"
	"net/http"
	"strconv"
)

func parseForce(r *http.Request) (bool, error) {
	value := r.URL.Query().Get("force")

	if value == "" {
		return false, nil
	}

	force, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf(
			"force must be true or false",
		)
	}

	return force, nil
}