package sqlstore

import (
	"time"

	"mamancompta/internal/entries"
)

// nanos convertit un instant en nanosecondes UTC ; l'instant nul devient 0.
func nanos(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixNano()
}

// instant fait le chemin inverse ; 0 redevient l'instant nul.
func instant(n int64) time.Time {
	if n == 0 {
		return time.Time{}
	}
	return time.Unix(0, n).UTC()
}

func rowOfEntry(e entries.Entry) entryRow {
	return entryRow{
		ID: e.ID, MerchantID: e.MerchantID, Kind: int(e.Kind), Amount: int64(e.Amount),
		Label: e.Label, SourceID: e.SourceID, Author: e.Author,
		OccurredOn: nanos(e.OccurredOn), RecordedAt: nanos(e.RecordedAt),
		Estimated: e.Estimated, Payment: int(e.Payment), Counterparty: e.Counterparty,
		Replaces: e.Replaces, Cancelled: e.Cancelled,
	}
}

func (r entryRow) entry() entries.Entry {
	return entries.Entry{
		Draft: entries.Draft{
			MerchantID: r.MerchantID, Kind: entries.Kind(r.Kind), Amount: entries.Amount(r.Amount),
			Label: r.Label, SourceID: r.SourceID, Author: r.Author, OccurredOn: instant(r.OccurredOn),
			Estimated: r.Estimated, Payment: entries.Payment(r.Payment), Counterparty: r.Counterparty,
		},
		ID: r.ID, RecordedAt: instant(r.RecordedAt), Replaces: r.Replaces, Cancelled: r.Cancelled,
	}
}

func rowOfSettlement(s entries.Settlement) settlementRow {
	return settlementRow{
		ID: s.ID, MerchantID: s.MerchantID, EntryID: s.EntryID, Amount: int64(s.Amount),
		OccurredOn: nanos(s.OccurredOn), RecordedAt: nanos(s.RecordedAt), Author: s.Author,
		SourceID: s.SourceID, Replaces: s.Replaces, Cancelled: s.Cancelled,
	}
}

func (r settlementRow) settlement() entries.Settlement {
	return entries.Settlement{
		ID: r.ID, MerchantID: r.MerchantID, EntryID: r.EntryID, Amount: entries.Amount(r.Amount),
		OccurredOn: instant(r.OccurredOn), RecordedAt: instant(r.RecordedAt), Author: r.Author,
		SourceID: r.SourceID, Replaces: r.Replaces, Cancelled: r.Cancelled,
	}
}
