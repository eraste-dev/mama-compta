package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"mamancompta/internal/activity"
)

type fakeActivity struct {
	filter  activity.Filter
	events  []activity.Event
	err     error
	cleared []string
}

func (f *fakeActivity) Recent(_ context.Context, filter activity.Filter) ([]activity.Event, error) {
	f.filter = filter
	return f.events, f.err
}
func (f *fakeActivity) Clear(_ context.Context, actor string) error {
	f.cleared = append(f.cleared, actor)
	return f.err
}

func activityRouter(f *fakeActivity) http.Handler {
	return NewRouter(Config{Administration: &fakeAdmin{}, Activity: f})
}

// NFR-005 : l'activité n'est lisible qu'avec une session.
func TestActivityRefusesAnonymousCalls(t *testing.T) {
	got := adminRequest{method: http.MethodGet, path: "/api/admin/activity"}.send(activityRouter(&fakeActivity{}))

	if got.Code != http.StatusUnauthorized {
		t.Fatalf("%d %s", got.Code, got.Body)
	}
}

func TestActivityShowsTracesWithoutAnyText(t *testing.T) {
	at := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	f := &fakeActivity{events: []activity.Event{{At: at, Action: activity.Chat, Provider: "local", Model: "qwen",
		DurationMs: 900, Result: activity.OK}}}

	got := adminRequest{method: http.MethodGet, path: "/api/admin/activity", cookie: "jeton-valide"}.send(activityRouter(f))

	want := `{"events":[{"at":"2026-12-21T10:00:00Z","action":"chat","provider":"local","model":"qwen","rank":0,` +
		`"durationMs":900,"result":"ok"}]}`
	if got.Code != http.StatusOK || got.Body.String() != want {
		t.Fatalf("%d %s", got.Code, got.Body)
	}
	if got.Header().Get("Cache-Control") != "no-store" {
		t.Error("réponse mise en cache")
	}
}

func TestActivityPassesTheFiltersAndRejectsUnknownOnes(t *testing.T) {
	f := &fakeActivity{}
	router := activityRouter(f)
	ok := adminRequest{method: http.MethodGet, cookie: "jeton-valide",
		path: "/api/admin/activity?action=chat&result=failed&provider=local&limit=20"}.send(router)
	if ok.Code != http.StatusOK || f.filter != (activity.Filter{Action: activity.Chat, Result: activity.Failed, Provider: "local", Limit: 20}) {
		t.Fatalf("%d %+v", ok.Code, f.filter)
	}
	for _, query := range []string{"action=tout", "result=%27%3B--", "provider=" + strings.Repeat("a", 65), "limit=-3", "limit=x"} {
		bad := adminRequest{method: http.MethodGet, cookie: "jeton-valide", path: "/api/admin/activity?" + query}.send(router)
		if bad.Code != http.StatusBadRequest {
			t.Errorf("%s : %d", query, bad.Code)
		}
	}
}

func TestActivityHidesAStorageError(t *testing.T) {
	got := adminRequest{method: http.MethodGet, path: "/api/admin/activity", cookie: "jeton-valide"}.
		send(activityRouter(&fakeActivity{err: errors.New("disque : /data/maman.db")}))

	if got.Code != http.StatusInternalServerError || strings.Contains(got.Body.String(), "maman.db") {
		t.Fatalf("%d %s", got.Code, got.Body)
	}
}

// NFR-005 : seule une session vide les logs, et l'acteur est transmis pour l'audit.
func TestClearingActivityNeedsASessionAndNamesTheActor(t *testing.T) {
	f := &fakeActivity{}
	router := activityRouter(f)

	anonymous := adminRequest{method: http.MethodDelete, path: "/api/admin/activity"}.send(router)
	foreign := adminRequest{method: http.MethodDelete, path: "/api/admin/activity", cookie: "jeton-valide", origin: "http://autre.example"}.send(router)
	ok := adminRequest{method: http.MethodDelete, path: "/api/admin/activity", cookie: "jeton-valide"}.send(router)

	if anonymous.Code != http.StatusUnauthorized || foreign.Code != http.StatusForbidden || ok.Code != http.StatusOK {
		t.Fatalf("codes %d %d %d", anonymous.Code, foreign.Code, ok.Code)
	}
	if len(f.cleared) != 1 || f.cleared[0] != "admin" {
		t.Fatalf("vidages %v", f.cleared)
	}
}

func TestActivityRouteIsAbsentWithoutTheService(t *testing.T) {
	got := adminRequest{method: http.MethodGet, path: "/api/admin/activity", cookie: "jeton-valide"}.
		send(NewRouter(Config{Administration: &fakeAdmin{}}))

	if got.Code != http.StatusNotFound {
		t.Fatalf("%d", got.Code)
	}
}
