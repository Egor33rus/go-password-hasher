package main

import (
    "database/sql"
    _ "github.com/go-sql-driver/mysql"
)

func InitDB() error { ... }
func AddUser(username, email, password string) error { ... }
func AuthenticateUser(username, password string) (bool, error) { ... }