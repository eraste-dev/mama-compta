// Package activitytest vérifie qu'un dépôt d'activité respecte le contrat commun (FR-044).
package activitytest

import (
	"context"
	"testing"
	"time"

	"mamancompta/internal/activity"
)

// RunRepositoryContract passe un dépôt neuf par comportement attendu : mémoire et base doivent se comporter pareil.
func RunRepositoryContract(t *testing.T, fresh func(t *testing.T) activity.Repository) {
	t.Helper()
	ctx := context.Background()
	at := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	call := func(offset time.Duration, action activity.Action, provider string, result activity.Result) activity.Event {
		return activity.Event{At: at.Add(offset), Action: action, Provider: provider, Model: "m", Rank: 1,
			DurationMs: 250, Result: result, Intent: "sale"}
	}

	// same compare deux traces ; les instants se comparent avec Equal, pas avec ==.
	same := func(a, b activity.Event) bool {
		instantA, instantB := a.At, b.At
		a.At, b.At = time.Time{}, time.Time{}
		return a == b && instantA.Equal(instantB)
	}
	t.Run("une trace relue est identique, la plus récente d'abord", func(t *testing.T) {
		repo := fresh(t)
		first, second := call(0, activity.Chat, "p", activity.OK), call(time.Minute, activity.Help, "q", activity.Failed)
		if err := repo.Append(ctx, []activity.Event{first, second}); err != nil {
			t.Fatal(err)
		}
		got, err := repo.List(ctx, activity.Filter{})
		if err != nil || len(got) != 2 || !same(got[0], second) || !same(got[1], first) {
			t.Fatalf("lecture %+v err %v", got, err)
		}
	})
	t.Run("les filtres se cumulent et la limite coupe", func(t *testing.T) {
		repo := fresh(t)
		_ = repo.Append(ctx, []activity.Event{
			call(0, activity.Chat, "p", activity.OK), call(time.Second, activity.Chat, "p", activity.Failed),
			call(2*time.Second, activity.Chat, "q", activity.Failed), call(3*time.Second, activity.Help, "p", activity.Failed),
		})
		got, _ := repo.List(ctx, activity.Filter{Action: activity.Chat, Provider: "p", Result: activity.Failed})
		if len(got) != 1 || got[0].At != at.Add(time.Second) {
			t.Fatalf("filtre %+v", got)
		}
		if limited, _ := repo.List(ctx, activity.Filter{Limit: 2}); len(limited) != 2 {
			t.Fatalf("limite %+v", limited)
		}
	})
	t.Run("la purge retire seulement les vieilles traces", func(t *testing.T) {
		repo := fresh(t)
		_ = repo.Append(ctx, []activity.Event{call(-48*time.Hour, activity.Chat, "p", activity.OK), call(0, activity.Chat, "p", activity.OK)})
		if err := repo.Purge(ctx, at.Add(-24*time.Hour)); err != nil {
			t.Fatal(err)
		}
		if got, _ := repo.List(ctx, activity.Filter{}); len(got) != 1 || got[0].At != at {
			t.Fatalf("après purge %+v", got)
		}
	})
	t.Run("vider supprime tout et la suite fonctionne", func(t *testing.T) {
		repo := fresh(t)
		_ = repo.Append(ctx, []activity.Event{call(0, activity.Chat, "p", activity.OK), call(time.Second, activity.Help, "q", activity.Failed)})
		if err := repo.Clear(ctx); err != nil {
			t.Fatal(err)
		}
		if got, _ := repo.List(ctx, activity.Filter{}); len(got) != 0 {
			t.Fatalf("après vidage %+v", got)
		}
		if err := repo.Append(ctx, []activity.Event{call(0, activity.Chat, "p", activity.OK)}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("un lot vide est accepté", func(t *testing.T) {
		if err := fresh(t).Append(ctx, nil); err != nil {
			t.Fatal(err)
		}
	})
}
