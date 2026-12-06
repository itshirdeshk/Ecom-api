package main

import (
	"fmt"
	"os"
)

func main() {
	cfg := config{
		addr: ":8080",
		db:   dbConfig{},
	}

	api := application{
		config: cfg,
	}

	if err := api.run(api.mount()); err != nil {
		fmt.Println("server has not started due to error:", err)
		os.Exit(1)
	}
}
