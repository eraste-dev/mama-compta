package activity_test

import (
	"testing"

	"mamancompta/internal/activity"
	"mamancompta/internal/activity/activitytest"
)

func TestMemoryRespectsTheRepositoryContract(t *testing.T) {
	activitytest.RunRepositoryContract(t, func(*testing.T) activity.Repository { return activity.NewMemory() })
}
