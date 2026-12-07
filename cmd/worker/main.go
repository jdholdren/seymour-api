package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/sethvargo/go-envconfig"

	_ "github.com/go-sql-driver/mysql"

	"github.com/jdholdren/seymour/internal/logger"
	"github.com/jdholdren/seymour/internal/migrations"
	seymysql "github.com/jdholdren/seymour/internal/mysql"
	"github.com/jdholdren/seymour/internal/seymour"
	"github.com/jdholdren/seymour/internal/worker"
)

type config struct {
	Database string `env:"DATABASE, required"`

	// The amount to wait between polls in milliseconds
	PollDelay int `env:"POLL_DELAY"`

	// What work types are accepted by this worker
	WorkTypes []seymour.WorkType `env:"WORK_TYPES"`

	// Maximum number of work items handled concurrently.
	WorkerLimit int `env:"WORKER_LIMIT, default=4"`
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	// Resolve only the database configuration needed by the worker process.
	var cfg config
	if err := envconfig.Process(ctx, &cfg); err != nil {
		return err
	}

	// Reject polling settings that would either spin continuously or disable workers.
	if err := cfg.validate(); err != nil {
		return err
	}

	slog.SetDefault(slog.New(logger.NewContextHandler(slog.NewTextHandler(os.Stdout, nil))))

	// Initialize the shared persistence layer before wiring the poller.
	db, err := sqlx.Open("mysql", cfg.Database)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	if err := migrations.Run(db, cfg.Database); err != nil {
		return err
	}
	repo := seymysql.New(db)

	// Share the repository between queue leasing and the feed-sync handler.
	handler := worker.NewHandler(repo)
	return runLoop(ctx, repo, handler, cfg.WorkTypes, cfg.PollDelay, cfg.WorkerLimit)
}

func (cfg config) validate() error {
	if cfg.PollDelay <= 0 {
		return fmt.Errorf("POLL_DELAY must be greater than zero")
	}
	if cfg.WorkerLimit <= 0 {
		return fmt.Errorf("WORKER_LIMIT must be greater than zero")
	}
	return nil
}

func runLoop(ctx context.Context, repo seymour.WorkQueueService, handler seymour.WorkHandler, workTypes []seymour.WorkType, pollDelay, workerLimit int) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	// Number of current worker routines fired off
	numWorkers := 0
	// When the next poll should occur
	var startPoll <-chan time.Time
	// The next work item to start up for
	var nextWorkItem chan seymour.WorkItem
	// When a worker is done (always non-nil)
	workDone := make(chan struct{})
	// When there's an error polling (always non-nil)
	pollErr := make(chan error)

	for ctx.Err() == nil {
		// Ensure that polling occurs if we're under concurrency limit and we're not already
		// awaiting a poll
		if numWorkers >= workerLimit {
			// Too many workers already, stop the next poll
			startPoll = nil
		} else if startPoll == nil && nextWorkItem == nil {
			// We have room for more work, make sure the startPoll timer is going
			startPoll = time.After(time.Duration(pollDelay) * time.Millisecond)
		}

		select {
		// Cancelation signal
		case <-ctx.Done():
			// Stop polling and all the fun things
			startPoll = nil
		case err := <-pollErr:
			cancel(err)
		case <-startPoll:
			startPoll = nil
			nextWorkItem = make(chan seymour.WorkItem)

			go func() {
				// Ask the work queue for another job
				workItem, err := repo.LeaseWork(ctx, workTypes, 5*time.Second)
				if errors.Is(err, seymour.ErrNotFound) {
					err = nil
				}
				if err != nil {
					ctxAwareSend(ctx, pollErr, err)
					return
				}

				ctxAwareSend(ctx, nextWorkItem, workItem)
			}()
		case work := <-nextWorkItem:
			nextWorkItem = nil

			// Might have gotten nothing back on poll
			if work.ID == "" {
				continue
			}

			// We're spinning up another worker
			numWorkers++
			go func(w seymour.WorkItem) {
				defer func() {
					workDone <- struct{}{}
				}()

				workCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer cancel()
				result, err := handler.Handle(workCtx, w)
				if err != nil {
					ctxAwareSend(ctx, pollErr, err)
					return
				}

				// Complete the work on the leaser, allowing a different timeout for talking to the db
				completeCtx, completeCancel := context.WithTimeout(context.Background(), 1*time.Second)
				defer completeCancel()
				if err := repo.CompleteWork(completeCtx, w.ID, w.FencingGeneration, result); err != nil {
					ctxAwareSend(ctx, pollErr, err)
				}
			}(work)
		case <-workDone:
			// Work is done, we freed up some concurrency
			numWorkers--
		}
	}

	for numWorkers > 0 {
		<-workDone
		numWorkers--
	}

	return context.Cause(ctx)
}

func ctxAwareSend[T any](ctx context.Context, c chan T, t T) {
	select {
	case c <- t:
	case <-ctx.Done():
		return
	}
}
