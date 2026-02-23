package main

import (
	"log"
	postgresql "notarisapp/connect/db/sql"
)

func main() {
	gorm := postgresql.ConnectDB()
	log.Println(gorm)
}
