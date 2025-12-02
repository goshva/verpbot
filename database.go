package main

import (
    "context"
    "fmt"
    "os"

    "github.com/jackc/pgx/v5"
    "github.com/joho/godotenv"
)

type Database struct {
    conn *pgx.Conn
}

func NewDatabase() (*Database, error) {
    godotenv.Load()
    
    connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
        os.Getenv("DB_USER"),
        os.Getenv("DB_PASSWORD"),
        os.Getenv("DB_HOST"),
        os.Getenv("DB_PORT"),
        os.Getenv("DB_NAME"))
    
    conn, err := pgx.Connect(context.Background(), connStr)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to database: %v", err)
    }
    
    database := &Database{conn: conn}
    if err := database.createTable(); err != nil {
        return nil, err
    }
    
    return database, nil
}

func (d *Database) createTable() error {
    query := `
        CREATE TABLE IF NOT EXISTS machines (
            id SERIAL PRIMARY KEY,
            user_id BIGINT NOT NULL,
            phone_number VARCHAR(20) NOT NULL,
            machine_type VARCHAR(50) NOT NULL,
            location_lat DECIMAL(10, 8) NOT NULL,
            location_lon DECIMAL(11, 8) NOT NULL,
            accepts_coins BOOLEAN NOT NULL,
            accepts_bills BOOLEAN NOT NULL,
            address TEXT NOT NULL,
            photo_url TEXT,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        )
    `
    
    _, err := d.conn.Exec(context.Background(), query)
    return err
}

func (d *Database) InsertMachine(machine *Machine) error {
    query := `
        INSERT INTO machines 
        (user_id, phone_number, machine_type, location_lat, location_lon, 
         accepts_coins, accepts_bills, address, photo_url)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
    `
    
    _, err := d.conn.Exec(context.Background(), query,
        machine.UserID,
        machine.PhoneNumber,
        machine.MachineType,
        machine.LocationLat,
        machine.LocationLon,
        machine.AcceptsCoins,
        machine.AcceptsBills,
        machine.Address,
        machine.PhotoURL,
    )
    
    return err
}

func (d *Database) Close() error {
    return d.conn.Close(context.Background())
}
