package main

import (
    "context"
    "fmt"
    "os"
    "time"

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
        );
        
        CREATE INDEX IF NOT EXISTS idx_user_id ON machines(user_id);
        CREATE INDEX IF NOT EXISTS idx_machine_type ON machines(machine_type);
    `
    
    _, err := d.conn.Exec(context.Background(), query)
    return err
}

func (d *Database) InsertMachine(machine *Machine) error {
    query := `
        INSERT INTO machines 
        (user_id, phone_number, machine_type, location_lat, location_lon, 
         accepts_coins, accepts_bills, address, photo_url, created_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
        RETURNING id
    `
    
    err := d.conn.QueryRow(context.Background(), query,
        machine.UserID,
        machine.PhoneNumber,
        machine.MachineType,
        machine.LocationLat,
        machine.LocationLon,
        machine.AcceptsCoins,
        machine.AcceptsBills,
        machine.Address,
        machine.PhotoURL,
        time.Now(),
    ).Scan(&machine.ID)
    
    return err
}

// Метод для получения машины по ID
func (d *Database) GetMachineByID(id int) (*Machine, error) {
    query := `
        SELECT id, user_id, phone_number, machine_type, location_lat, location_lon,
               accepts_coins, accepts_bills, address, photo_url, created_at
        FROM machines WHERE id = $1
    `
    
    var machine Machine
    err := d.conn.QueryRow(context.Background(), query, id).Scan(
        &machine.ID,
        &machine.UserID,
        &machine.PhoneNumber,
        &machine.MachineType,
        &machine.LocationLat,
        &machine.LocationLon,
        &machine.AcceptsCoins,
        &machine.AcceptsBills,
        &machine.Address,
        &machine.PhotoURL,
        &machine.CreatedAt,
    )
    
    if err != nil {
        return nil, err
    }
    
    return &machine, nil
}

// Метод для получения всех машин пользователя
func (d *Database) GetMachinesByUserID(userID int64) ([]Machine, error) {
    query := `
        SELECT id, user_id, phone_number, machine_type, location_lat, location_lon,
               accepts_coins, accepts_bills, address, photo_url, created_at
        FROM machines WHERE user_id = $1 ORDER BY created_at DESC
    `
    
    rows, err := d.conn.Query(context.Background(), query, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var machines []Machine
    for rows.Next() {
        var machine Machine
        err := rows.Scan(
            &machine.ID,
            &machine.UserID,
            &machine.PhoneNumber,
            &machine.MachineType,
            &machine.LocationLat,
            &machine.LocationLon,
            &machine.AcceptsCoins,
            &machine.AcceptsBills,
            &machine.Address,
            &machine.PhotoURL,
            &machine.CreatedAt,
        )
        if err != nil {
            return nil, err
        }
        machines = append(machines, machine)
    }
    
    return machines, nil
}

func (d *Database) Close() error {
    if d.conn != nil {
        return d.conn.Close(context.Background())
    }
    return nil
}