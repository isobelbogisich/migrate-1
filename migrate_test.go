package migrate

import (
	"testing"

	"github.com/golang-migrate/migrate/v4/database/stub"
	sourceStub "github.com/golang-migrate/migrate/v4/source/stub"
)

func TestForce(t *testing.T) {
	// Create a stub source driver with migrations 1, 2, and 3
	cfg := sourceStub.Config{
		Migrations: sourceStub.Migrations{
			1: &sourceStub.Migration{Version: 1},
			2: &sourceStub.Migration{Version: 2},
			3: &sourceStub.Migration{Version: 3},
		},
	}
	s, err := sourceStub.WithInstance(&cfg)
	if err != nil {
		t.Fatal(err)
	}

	d, err := stub.WithInstance(&stub.Config{})
	if err != nil {
		t.Fatal(err)
	}

	m, err := NewWithInstance(s, d)
	if err != nil {
		t.Fatal(err)
	}

	// TestForceValidVersion
	err = m.Force(2)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	version, dirty, err := d.Version()
	if err != nil {
		t.Fatal(err)
	}
	if version != 2 || dirty {
		t.Errorf("expected version 2 and not dirty, got version %d and dirty %t", version, dirty)
	}

	// TestForceVersionMinusOne
	err = m.Force(-1)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	version, dirty, err = d.Version()
	if err != nil {
		t.Fatal(err)
	}
	if version != -1 || dirty {
		t.Errorf("expected version -1 and not dirty, got version %d and dirty %t", version, dirty)
	}

	// TestForceNonExistentVersion
	err = m.Force(999)
	if err != ErrVersionNotFound {
		t.Errorf("expected ErrVersionNotFound, got %v", err)
	}
	version, dirty, err = d.Version()
	if err != nil {
		t.Fatal(err)
	}
	if version != -1 || dirty {
		t.Errorf("expected database state to remain unchanged (version -1, not dirty), got version %d and dirty %t", version, dirty)
	}

	// TestForceNegativeVersion
	err = m.Force(-2)
	if err != ErrInvalidVersion {
		t.Errorf("expected ErrInvalidVersion, got %v", err)
	}
	version, dirty, err = d.Version()
	if err != nil {
		t.Fatal(err)
	}
	if version != -1 || dirty {
		t.Errorf("expected database state to remain unchanged (version -1, not dirty), got version %d and dirty %t", version, dirty)
	}
}
