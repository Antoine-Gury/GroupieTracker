package main

import (
	"groupietracker/src"
	"log"
)

func main() {
	if db, err := src.ConnectDB(); err != nil {
		log.Printf("Avertissement: démarrage sans DB (%v)", err)
	} else {
		if err := src.Migrate(db); err != nil {
			log.Printf("Avertissement: migration DB ignorée (%v)", err)
		}
		defer db.Close()
	}

	srv, err := src.NewServer()
	if err != nil {
		log.Fatalf("initialisation impossible: %v", err)
	}
	if err := srv.Start(); err != nil {
		log.Fatalf("serveur arrêté: %v", err)
	}
}
