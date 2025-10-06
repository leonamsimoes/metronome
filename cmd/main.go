package cmd

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/leonamsimoes/metronome/internal/application"
	service "github.com/leonamsimoes/metronome/internal/metronome"
)

// Execute executes the metronome system
func Execute() {
	main()
}

func main() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	svc := service.New()
	cli := application.New(&svc)

	err := cli.Valid()
	if err != nil {
		log.Fatal(err, "inputs are not valid")
	}

	ctx, cancel := context.WithTimeout(context.Background(), cli.TimeOut())
	go func() {
		<-sigChan
		log.Println("\nclosing...")
		cancel()
	}()

	cli.Calculate()

	done := make(chan struct{})
	go func() {
		defer close(done)
		cli.Start(ctx)
	}()
	<-done
}
