package activity

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

const (
	queueSize     = 512
	batchSize     = 50
	flushEvery    = time.Second
	purgeEvery    = time.Hour
	writeDeadline = 5 * time.Second
)

// Recorder écrit les traces hors du chemin de la conversation (FR-044) : Record ne bloque jamais et ne rend aucune
// erreur. Si le stockage est lent ou en panne, les traces en trop sont abandonnées, jamais la réponse à la commerçante.
//
// Pattern : Producteur-consommateur (file bornée, un seul écrivain).
type Recorder struct {
	repo    Repository
	now     func() time.Time
	queue   chan Event
	stop    chan struct{}
	done    sync.WaitGroup
	dropped atomic.Int64
}

// NewRecorder démarre l'écrivain. Il purge les traces trop vieilles au départ puis chaque heure.
func NewRecorder(repo Repository, now func() time.Time) *Recorder {
	r := &Recorder{repo: repo, now: now, queue: make(chan Event, queueSize), stop: make(chan struct{})}
	r.done.Add(1)
	go r.run()
	return r
}

// Record met une trace en file. La file pleine abandonne la trace (comptée, signalée à l'écriture suivante).
func (r *Recorder) Record(event Event) {
	select {
	case r.queue <- event:
	default:
		r.dropped.Add(1)
	}
}

// Close écrit ce qui reste puis arrête l'écrivain.
func (r *Recorder) Close() {
	close(r.stop)
	r.done.Wait()
}

func (r *Recorder) run() {
	defer r.done.Done()
	flush, purge := time.NewTicker(flushEvery), time.NewTicker(purgeEvery)
	defer flush.Stop()
	defer purge.Stop()
	var batch []Event
	write := func() {
		r.write(batch)
		batch = batch[:0]
	}
	r.purge()
	for {
		select {
		case event := <-r.queue:
			if batch = append(batch, event); len(batch) >= batchSize {
				write()
			}
		case <-flush.C:
			write()
		case <-purge.C:
			r.purge()
		case <-r.stop:
			r.drain(&batch)
			write()
			return
		}
	}
}

// drain reprend ce qui attend dans la file, sans l'attendre.
func (r *Recorder) drain(batch *[]Event) {
	for {
		select {
		case event := <-r.queue:
			*batch = append(*batch, event)
		default:
			return
		}
	}
}

// write enregistre un lot. Une erreur est journalisée sans contenu : la perte des traces est acceptée.
func (r *Recorder) write(batch []Event) {
	if lost := r.dropped.Swap(0); lost > 0 {
		slog.Warn("logs : traces abandonnées, file pleine", "count", lost)
	}
	if len(batch) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), writeDeadline)
	defer cancel()
	if err := r.repo.Append(ctx, batch); err != nil {
		slog.Error("logs : écriture impossible", "error", err, "count", len(batch))
	}
}

func (r *Recorder) purge() {
	ctx, cancel := context.WithTimeout(context.Background(), writeDeadline)
	defer cancel()
	if err := r.repo.Purge(ctx, r.now().Add(-Retention)); err != nil {
		slog.Error("logs : purge impossible", "error", err)
	}
}
