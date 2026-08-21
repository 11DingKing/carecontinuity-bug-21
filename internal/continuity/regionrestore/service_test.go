package regionrestore_test

import (
	"reflect"
	"testing"

	"carecontinuity/internal/continuity/regionrestore"
)

func TestLegacyRegionRegistryPublicBehavior(t *testing.T) {
	coordinator := regionrestore.NewCoordinator()
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("legacy empty state panicked: %v", recovered)
		}
	}()
	if got := coordinator.ImportLegacy("region-empty", nil, "first-record"); !reflect.DeepEqual(got, []string{"first-record"}) {
		t.Fatalf("unexpected empty-state recovery result: %v", got)
	}
	if got := coordinator.ImportLegacy("region-existing", []string{"old"}, "new"); !reflect.DeepEqual(got, []string{"old", "new"}) {
		t.Fatalf("existing-state recovery result: %v", got)
	}
}
