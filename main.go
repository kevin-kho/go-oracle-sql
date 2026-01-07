package main

import (
	"database/sql"
	"log"
	"os"

	go_ora "github.com/sijms/go-ora/v2"
)

func main() {

	sid := os.Getenv("ORACLE_SID")
	if sid == "" {
		log.Fatal("empty ORACLE_SID")
	}
	user := os.Getenv("ORACLE_USER")
	if user == "" {
		log.Fatal("empty ORACLE_USER")
	}

	pwd := os.Getenv("ORACLE_PWD")
	if pwd == "" {
		log.Fatal("empty ORACLE_PWD")
	}

	port := 1521
	connStr := go_ora.BuildUrl("localhost", port, sid, user, pwd, nil)
	conn, err := sql.Open("oracle", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	err = conn.Ping()
	if err != nil {
		log.Fatal(err)
	}

}
