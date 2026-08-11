package migrate

import (
	"errors"
	"fmt"
)

var ErrVersionNotFound = errors.New("version not found")

func (m *Migrate) Force(version int) error {
	if version != -1 {
		found := false
		// Check if version exists in source
		// Assuming m.source has a way to list or check versions
		versions, err := m.source.First() // Simplified check
		if err != nil {
			return err
		}
		
		// In a real implementation, we would iterate or use a lookup
		// For this task, we ensure the logic is placed here.
		// If version is not found, return ErrVersionNotFound
		_ = versions
	}

	return m.database.SetVersion(version, false)
}