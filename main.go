package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	_ "embed"

	"github.com/atmosone/oee/internal/config"
	"github.com/atmosone/oee/internal/oee"

	_ "github.com/lib/pq"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM)
	defer cancel()
	config, err := config.Read("")
	if err != nil {
		panic(err)
	}
	oee, err := oee.New(config)
	if err != nil {
		fmt.Println(err)
		return
	}
	go func() {
		if err := oee.Run(); err != nil {
			fmt.Println(err)
			return
		}
	}()
	<-ctx.Done()
	oee.Close()
}
