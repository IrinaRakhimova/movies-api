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

func parsePagination(
	r *http.Request,
) (int, int, error) {
	page := 0
	size := 10

	if value := r.URL.Query().Get("page"); value != "" {
		parsedPage, err := strconv.Atoi(value)
		if err != nil {
			return 0, 0, fmt.Errorf(
				"page must be an integer",
			)
		}

		page = parsedPage
	}

	if value := r.URL.Query().Get("size"); value != "" {
		parsedSize, err := strconv.Atoi(value)
		if err != nil {
			return 0, 0, fmt.Errorf(
				"size must be an integer",
			)
		}

		size = parsedSize
	}

	if page < 0 {
		return 0, 0, fmt.Errorf(
			"page cannot be negative",
		)
	}

	if size < 1 || size > 100 {
		return 0, 0, fmt.Errorf(
			"size must be between 1 and 100",
		)
	}

	return page, size, nil
}

func parseOptionalPositiveInt64(
	r *http.Request,
	name string,
) (int64, error) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return 0, nil
	}

	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed < 1 {
		return 0, fmt.Errorf(
			"%s must be a positive integer",
			name,
		)
	}

	return parsed, nil
}
