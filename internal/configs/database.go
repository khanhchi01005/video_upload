package configs

import (
    "os"
    "strconv"

    "github.com/joho/godotenv"
)
type Config struct {
    Database Database
    Token    Token
}

type Database struct {
    Host     string
    Port     string
    Username string
    Password string
    Name     string
}

type Token struct {
    Expiration int64
}

func LoadConfig() (*Config, error) {
    if err := godotenv.Load(); err != nil {
        return nil, err
    }

    expiration, err := strconv.ParseInt(
        os.Getenv("TOKEN_EXPIRATION"), 10, 64,
    )
    if err != nil {
        return nil, err
    }

    return &Config{
        Database: Database{
            Host:     "127.0.0.1",
            Port:     os.Getenv("MYSQL_PORT"),
            Username: os.Getenv("MYSQL_USER"),
            Password: os.Getenv("MYSQL_PASSWORD"),
            Name:     os.Getenv("MYSQL_DATABASE"),
        },
        Token: Token{
            Expiration: expiration,
        },
    }, nil
}