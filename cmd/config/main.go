package main

import (
	"database/sql"
	"flag"
	"fmt"

	"github.com/atmosone/oee/internal/config"
	_ "github.com/lib/pq"
)

var configFilePath = flag.String("config", "", ".json config file path")

func main() {
	flag.Parse()
	config, err := config.Read(*configFilePath)
	if err != nil {
		fmt.Println(err)
		return
	}

	db, err := sql.Open("postgres", config.Postgres.DSN)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("ok")
}
