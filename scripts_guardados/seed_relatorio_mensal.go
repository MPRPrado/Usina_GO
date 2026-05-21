package main

import (
	"GoUsina/config"
	"GoUsina/scripts_guardados/seeddata"
	"log"
)

func main() {
	config.ConnectDB()
	if err := seeddata.Run(config.DB, seeddata.Config{
		Label: "Seed legado solar_teste",
	}); err != nil {
		log.Fatal(err)
	}
}
