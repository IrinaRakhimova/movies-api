package service

import (
	"fmt"
	"time"
)

func validateBirthDate(value string) error {
	if value == "" {
		return fmt.Errorf(
			"%w: birthDate is required",
			ErrInvalidInput,
		)
	}

	_, err := time.Parse("2006-01-02", value)
	if err != nil {
		return fmt.Errorf(
			"%w: birthDate must use YYYY-MM-DD format",
			ErrInvalidInput,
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
				ErrInvalidInput,
			)
		}

		if _, exists := seen[id]; exists {
			return fmt.Errorf(
				"%w: movie ID %d appears more than once",
				ErrInvalidInput,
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
				ErrInvalidInput,
				entity,
			)
		}

		if _, exists := seen[id]; exists {
			return fmt.Errorf(
				"%w: %s ID %d appears more than once",
				ErrInvalidInput,
				entity,
				id,
			)
		}

		seen[id] = struct{}{}
	}

	return nil
}
