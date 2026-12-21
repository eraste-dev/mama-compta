package sqlstore

import (
	"path/filepath"
	"testing"

	"mamancompta/internal/activity"
	"mamancompta/internal/activity/activitytest"
)

func TestActivityRespectsTheRepositoryContract(t *testing.T) {
	activitytest.RunRepositoryContract(t, func(t *testing.T) activity.Repository {
		store, err := Open(filepath.Join(t.TempDir(), "test.db"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		return store.Activity()
	})
}
