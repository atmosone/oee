package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGINT,
	)
	defer cancel()
	target, err := url.Parse("http://172.16.10.238:8880")
	if err != nil {
		return
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	router := http.NewServeMux()
	router.Handle("/oee/", proxy)
	server := &http.Server{
		Addr:    ":9990",
		Handler: router,
	}
	go func() {
		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			fmt.Println(err)
			return
		}
	}()

	<-ctx.Done()
	if err := server.Shutdown(context.TODO()); err != nil {
		fmt.Println(err)
	}
}
