package service

import (
	"fmt"
	"time"

	"movies/apperror"
)

func validateBirthDate(value string) error {
	if value == "" {
		return fmt.Errorf(
			"%w: birthDate is required",
			apperror.ErrInvalidInput,
		)
	}

	_, err := time.Parse("2006-01-02", value)
	if err != nil {
		return fmt.Errorf(
			"%w: birthDate must use YYYY-MM-DD format",
			apperror.ErrInvalidInput,
		)
	}

	return nil
}

func validateIDs(ids []int) error {
	seen := make(map[int]struct{}, len(ids))

	for _, id := range ids {
		if id < 1 {
			return fmt.Errorf(
				"%w: movie IDs must be positive integers",
				apperror.ErrInvalidInput,
			)
		}

		if _, exists := seen[id]; exists {
			return fmt.Errorf(
				"%w: movie ID %d appears more than once",
				apperror.ErrInvalidInput,
				id,
			)
		}

		seen[id] = struct{}{}
	}

	return nil
}

func validateAssociationIDs(ids []int, entity string) error {
	seen := make(map[int]struct{}, len(ids))

	for _, id := range ids {
		if id < 1 {
			return fmt.Errorf(
				"%w: %s IDs must be positive integers",
				apperror.ErrInvalidInput,
				entity,
			)
		}

		if _, exists := seen[id]; exists {
			return fmt.Errorf(
				"%w: %s ID %d appears more than once",
				apperror.ErrInvalidInput,
				entity,
				id,
			)
		}

		seen[id] = struct{}{}
	}

	return nil
}
