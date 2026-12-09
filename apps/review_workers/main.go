// Command review_workers runs T0/T1/T2 scanner shards and two-stage fix verification sandboxes.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Println("review_workers initialized (awaiting Redis Streams job queue wiring)")
	<-ctx.Done()
	log.Println("review_workers shutting down cleanly")
}
