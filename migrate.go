package migrate

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/source"
)

// DefaultPrefetchMigrations is the number of migrations to prefetch.
// This is useful to avoid roundtrips to the source driver.
var DefaultPrefetchMigrations = uint(10)

var (
	ErrNoChange         = errors.New("no change")
	ErrNilVersion       = errors.New("no migrations applied")
	ErrLocked           = errors.New("database locked")
	ErrLockTimeout      = errors.New("timeout: database locked")
	ErrInvalidVersion   = errors.New("invalid version")
	ErrVersionNotFound  = errors.New("migration version not found")
)

// Migrate represents the main migrator.
type Migrate struct {
	// version is the current version of the database.
	// It is -1 if no migrations have been applied.
	version int

	// isDirty is true if the database is in a dirty state.
	isDirty bool

	// source is the source driver.
	source source.Driver

	// db is the database driver.
	db database.Driver

	// prefetchMigrations is the number of migrations to prefetch.
	prefetchMigrations uint

	// lockState is the state of the lock.
	lockState sync.Mutex
	locked    bool
}

// New returns a new Migrate instance.
func New(sourceURL, databaseURL string) (*Migrate, error) {
	s, err := source.Open(sourceURL)
	if err != nil {
		return nil, err
	}

	d, err := database.Open(databaseURL)
	if err != nil {
		return nil, err
	}

	return NewWithInstance(s, d)
}

// NewWithInstance returns a new Migrate instance with the given source and database drivers.
func NewWithInstance(sourceInstance source.Driver, databaseInstance database.Driver) (*Migrate, error) {
	m := &Migrate{
		version:            -1,
		source:             sourceInstance,
		db:                 databaseInstance,
		prefetchMigrations: DefaultPrefetchMigrations,
	}

	return m, nil
}

// Close closes the source and database drivers.
func (m *Migrate) Close() (error, error) {
	serr := m.source.Close()
	derr := m.db.Close()
	return serr, derr
}

// Force sets a version and removes the dirty flag.
// If version is -1, it will reset the version to -1 and remove the dirty flag.
func (m *Migrate) Force(version int) error {
	if version < -1 {
		return ErrInvalidVersion
	}

	if version >= 0 {
		firstVersion, err := m.source.First()
		if err != nil {
			return err
		}

		found := false
		v := firstVersion
		for {
			if v == uint(version) {
				found = true
				break
			}
			next, err := m.source.Next(v)
			if err != nil {
				break
			}
			v = next
		}

		if !found {
			return ErrVersionNotFound
		}
	}

	if m.isLocked() {
		return ErrLocked
	}

	m.lock()
	defer m.unlock()

	if err := m.db.SetVersion(version, false); err != nil {
		return err
	}

	m.version = version
	m.isDirty = false
	return nil
}

func (m *Migrate) lock() {
	m.lockState.Lock()
	m.locked = true
}

func (m *Migrate) unlock() {
	m.locked = false
	m.lockState.Unlock()
}

func (m *Migrate) isLocked() bool {
	return m.locked
}
