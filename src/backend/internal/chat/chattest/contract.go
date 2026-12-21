package chattest

import (
	"context"
	"errors"
	"testing"
	"time"

	"mamancompta/internal/chat"
)

// RunRepositoryContract vérifie qu'un dépôt respecte le comportement attendu (FR-039). Chaque appel reçoit un
// dépôt neuf.
func RunRepositoryContract(t *testing.T, fresh func(t *testing.T) chat.Repository) {
	t.Helper()
	ctx := context.Background()
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	said := func(text string, offset time.Duration) chat.Line {
		return chat.Line{Author: chat.AuthorMerch, Text: text, At: at.Add(offset)}
	}

	t.Run("une première phrase crée la conversation et la reprise rend les échanges dans l'ordre", func(t *testing.T) {
		repo := fresh(t)
		must(t, repo.AddUserLine(ctx, "m1", "chat-0001", "Riz", said("riz", 0)))
		must(t, repo.AddReply(ctx, "m1", "chat-0001", chat.Line{Author: chat.AuthorSystem, Text: "ok", At: at.Add(time.Second)}))
		lines, err := repo.Lines(ctx, "m1", "chat-0001", at.Add(-time.Hour))
		if err != nil || len(lines) != 2 || lines[0].Text != "riz" || lines[1].Author != chat.AuthorSystem {
			t.Fatalf("lines %+v err %v", lines, err)
		}
	})
	t.Run("les derniers échanges seuls sont rendus, dans l'ordre", func(t *testing.T) {
		repo := fresh(t)
		must(t, repo.AddUserLine(ctx, "m1", "chat-0001", "t", said("un", 0)))
		for i, text := range []string{"deux", "trois", "quatre"} {
			must(t, repo.AddReply(ctx, "m1", "chat-0001", said(text, time.Duration(i+1)*time.Second)))
		}
		last, err := repo.Recent(ctx, "m1", "chat-0001", at.Add(-time.Hour), 2)
		if err != nil || len(last) != 2 || last[0].Text != "trois" || last[1].Text != "quatre" {
			t.Fatalf("derniers %+v err %v", last, err)
		}
		all, err := repo.Recent(ctx, "m1", "chat-0001", at.Add(-time.Hour), 10)
		if err != nil || len(all) != 4 || all[0].Text != "un" {
			t.Fatalf("tous %+v err %v", all, err)
		}
		if _, err := repo.Recent(ctx, "m2", "chat-0001", at.Add(-time.Hour), 2); !errors.Is(err, chat.ErrNotFound) {
			t.Fatalf("autre commerçante : %v", err)
		}
	})
	t.Run("une réponse sans conversation est refusée", func(t *testing.T) {
		if err := fresh(t).AddReply(ctx, "m1", "chat-0001", said("x", 0)); !errors.Is(err, chat.ErrNotFound) {
			t.Fatalf("err %v", err)
		}
	})
	t.Run("une autre commerçante ne voit rien", func(t *testing.T) {
		repo := fresh(t)
		must(t, repo.AddUserLine(ctx, "m1", "chat-0001", "Riz", said("riz", 0)))
		if _, err := repo.Lines(ctx, "m2", "chat-0001", at.Add(-time.Hour)); !errors.Is(err, chat.ErrNotFound) {
			t.Fatalf("lecture %v", err)
		}
		if err := repo.Delete(ctx, "m2", "chat-0001"); !errors.Is(err, chat.ErrNotFound) {
			t.Fatalf("suppression %v", err)
		}
		if list, _ := repo.List(ctx, "m2", at.Add(-time.Hour)); len(list) != 0 {
			t.Fatalf("liste %+v", list)
		}
	})
	t.Run("épinglée d'abord, puis la plus récente", func(t *testing.T) {
		repo := fresh(t)
		must(t, repo.AddUserLine(ctx, "m1", "chat-0001", "ancienne", said("a", 0)))
		must(t, repo.AddUserLine(ctx, "m1", "chat-0002", "récente", said("b", time.Hour)))
		must(t, repo.Pin(ctx, "m1", "chat-0001", true))
		list, _ := repo.List(ctx, "m1", at.Add(-time.Hour))
		if len(list) != 2 || list[0].ID != "chat-0001" || !list[0].Pinned {
			t.Fatalf("liste %+v", list)
		}
	})
	t.Run("renommer, supprimer", func(t *testing.T) {
		repo := fresh(t)
		must(t, repo.AddUserLine(ctx, "m1", "chat-0001", "Riz", said("riz", 0)))
		must(t, repo.Rename(ctx, "m1", "chat-0001", "Marché"))
		if list, _ := repo.List(ctx, "m1", at.Add(-time.Hour)); list[0].Title != "Marché" {
			t.Fatalf("liste %+v", list)
		}
		must(t, repo.Delete(ctx, "m1", "chat-0001"))
		if _, err := repo.Lines(ctx, "m1", "chat-0001", at.Add(-time.Hour)); !errors.Is(err, chat.ErrNotFound) {
			t.Fatalf("err %v", err)
		}
	})
	t.Run("la purge retire les conversations anciennes", func(t *testing.T) {
		repo := fresh(t)
		must(t, repo.AddUserLine(ctx, "m1", "chat-0001", "vieille", said("a", 0)))
		must(t, repo.AddUserLine(ctx, "m1", "chat-0002", "neuve", said("b", 48*time.Hour)))
		must(t, repo.Purge(ctx, at.Add(24*time.Hour)))
		list, _ := repo.List(ctx, "m1", at.Add(-time.Hour))
		if len(list) != 1 || list[0].ID != "chat-0002" {
			t.Fatalf("liste %+v", list)
		}
	})
	t.Run("une conversation pleine refuse un échange de plus", func(t *testing.T) {
		repo := fresh(t)
		must(t, repo.AddUserLine(ctx, "m1", "chat-0001", "t", said("0", 0)))
		var err error
		for i := 1; i <= chat.MaxLines && err == nil; i++ {
			err = repo.AddReply(ctx, "m1", "chat-0001", said("x", time.Duration(i)*time.Second))
		}
		if !errors.Is(err, chat.ErrFull) {
			t.Fatalf("err %v", err)
		}
	})
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
