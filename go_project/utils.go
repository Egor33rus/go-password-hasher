package main

import (
    "golang.org/x/crypto/bcrypt"
    // другие импорты
)

func HandleError(err error, message string) { ... }
func HashPassword(password string) (string, error) { ... }
func CheckPassword(hashedPassword, password string) bool { ... }