package database

import (
    "context"
    "fmt"
    "os"
    "time"

    "verpbot/internal/models"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/joho/godotenv"
)

// Database структура для работы с базой данных
type Database struct {
    pool *pgxpool.Pool
}

// NewDatabase создает новое подключение к базе данных
func NewDatabase() (*Database, error) {
    // Загружаем переменные окружения
    if err := godotenv.Load(); err != nil {
        fmt.Printf("Warning: .env file not found: %v\n", err)
    }

    // Формируем строку подключения
    connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=require",
        os.Getenv("DB_USER"),
        os.Getenv("DB_PASSWORD"),
        os.Getenv("DB_HOST"),
        os.Getenv("DB_PORT"),
        os.Getenv("DB_NAME"))

    fmt.Printf("Connecting to database: %s@%s:%s\n", 
        os.Getenv("DB_USER"), 
        os.Getenv("DB_HOST"), 
        os.Getenv("DB_PORT"))

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    // Создаем конфигурацию пула соединений
    config, err := pgxpool.ParseConfig(connStr)
    if err != nil {
        return nil, fmt.Errorf("failed to parse connection string: %v", err)
    }

    // Настройки пула соединений
    config.MaxConns = 25
    config.MinConns = 5
    config.MaxConnLifetime = 30 * time.Minute
    config.MaxConnIdleTime = 5 * time.Minute
    config.HealthCheckPeriod = 1 * time.Minute
    config.ConnConfig.ConnectTimeout = 10 * time.Second

    // Создаем пул соединений
    pool, err := pgxpool.NewWithConfig(ctx, config)
    if err != nil {
        return nil, fmt.Errorf("failed to create connection pool: %v", err)
    }

    // Проверяем подключение
    if err := pool.Ping(ctx); err != nil {
        pool.Close()
        return nil, fmt.Errorf("failed to ping database: %v", err)
    }

    db := &Database{pool: pool}
    
    // Создаем/обновляем таблицы
    if err := db.migrateTables(ctx); err != nil {
        pool.Close()
        return nil, fmt.Errorf("failed to migrate tables: %v", err)
    }

    fmt.Println("✅ Database connected and migrated successfully")
    return db, nil
}

// migrateTables создает или обновляет таблицы
func (d *Database) migrateTables(ctx context.Context) error {
    // Создаем таблицу автоматов если она не существует
    machineTableQuery := `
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
            is_active BOOLEAN DEFAULT TRUE,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            notes TEXT DEFAULT ''
        )
    `

    _, err := d.pool.Exec(ctx, machineTableQuery)
    if err != nil {
        return fmt.Errorf("failed to create machines table: %v", err)
    }

    // Удаляем старые колонки связанные со звонками если они есть
    removeColumns := []string{
        `ALTER TABLE machines DROP COLUMN IF EXISTS call_count`,
        `ALTER TABLE machines DROP COLUMN IF EXISTS last_call_at`,
        `ALTER TABLE machines DROP COLUMN IF EXISTS next_call_at`,
    }

    for _, query := range removeColumns {
        d.pool.Exec(ctx, query) // Игнорируем ошибки если колонок нет
    }

    // Создаем индексы если их нет
    indexQueries := []string{
        `CREATE INDEX IF NOT EXISTS idx_user_id ON machines(user_id)`,
        `CREATE INDEX IF NOT EXISTS idx_machine_type ON machines(machine_type)`,
        `CREATE INDEX IF NOT EXISTS idx_created_at ON machines(created_at)`,
        `CREATE INDEX IF NOT EXISTS idx_is_active ON machines(is_active)`,
    }

    for _, query := range indexQueries {
        _, err = d.pool.Exec(ctx, query)
        if err != nil {
            fmt.Printf("Warning: Failed to create index: %v\n", err)
        }
    }

    // Удаляем таблицу call_results если она существует
    dropCallResultsQuery := `DROP TABLE IF EXISTS call_results`
    d.pool.Exec(ctx, dropCallResultsQuery)

    fmt.Println("✅ Tables migrated successfully")
    return nil
}

// IsAlive проверяет доступность базы данных
func (d *Database) IsAlive() bool {
    if d.pool == nil {
        return false
    }
    
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    return d.pool.Ping(ctx) == nil
}

// InsertMachine добавляет новую машину в базу данных
func (d *Database) InsertMachine(machine *models.Machine) error {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    query := `
        INSERT INTO machines 
        (user_id, phone_number, machine_type, location_lat, location_lon, 
         accepts_coins, accepts_bills, address, photo_url, is_active, created_at, notes)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
        RETURNING id
    `

    err := d.pool.QueryRow(ctx, query,
        machine.UserID,
        machine.PhoneNumber,
        machine.MachineType,
        machine.LocationLat,
        machine.LocationLon,
        machine.AcceptsCoins,
        machine.AcceptsBills,
        machine.Address,
        machine.PhotoURL,
        machine.IsActive,
        time.Now(),
        machine.Notes,
    ).Scan(&machine.ID)

    if err != nil {
        return fmt.Errorf("failed to insert machine: %v", err)
    }

    return nil
}

// GetMachineByID получает машину по ID
func (d *Database) GetMachineByID(id int) (*models.Machine, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    query := `
        SELECT id, user_id, phone_number, machine_type, location_lat, location_lon,
               accepts_coins, accepts_bills, address, photo_url, is_active, 
               created_at, notes
        FROM machines WHERE id = $1
    `

    var machine models.Machine
    err := d.pool.QueryRow(ctx, query, id).Scan(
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
        &machine.IsActive,
        &machine.CreatedAt,
        &machine.Notes,
    )

    if err != nil {
        return nil, fmt.Errorf("failed to get machine by ID: %v", err)
    }

    return &machine, nil
}

// GetAllMachines получает все машины с пагинацией
func (d *Database) GetAllMachines(limit, offset int) ([]models.Machine, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    query := `
        SELECT id, user_id, phone_number, machine_type, location_lat, location_lon,
               accepts_coins, accepts_bills, address, photo_url, is_active, 
               created_at, notes
        FROM machines 
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2
    `

    rows, err := d.pool.Query(ctx, query, limit, offset)
    if err != nil {
        return nil, fmt.Errorf("failed to query machines: %v", err)
    }
    defer rows.Close()

    var machines []models.Machine
    for rows.Next() {
        var machine models.Machine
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
            &machine.IsActive,
            &machine.CreatedAt,
            &machine.Notes,
        )
        if err != nil {
            return nil, fmt.Errorf("failed to scan machine row: %v", err)
        }
        machines = append(machines, machine)
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("rows error: %v", err)
    }

    return machines, nil
}

// GetMachinesByUserID получает все машины пользователя
func (d *Database) GetMachinesByUserID(userID int64) ([]models.Machine, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    query := `
        SELECT id, user_id, phone_number, machine_type, location_lat, location_lon,
               accepts_coins, accepts_bills, address, photo_url, is_active, 
               created_at, notes
        FROM machines WHERE user_id = $1 ORDER BY created_at DESC
    `

    rows, err := d.pool.Query(ctx, query, userID)
    if err != nil {
        return nil, fmt.Errorf("failed to query user machines: %v", err)
    }
    defer rows.Close()

    var machines []models.Machine
    for rows.Next() {
        var machine models.Machine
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
            &machine.IsActive,
            &machine.CreatedAt,
            &machine.Notes,
        )
        if err != nil {
            return nil, fmt.Errorf("failed to scan machine row: %v", err)
        }
        machines = append(machines, machine)
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("rows error: %v", err)
    }

    return machines, nil
}

// GetTotalMachinesCount получает общее количество машин
func (d *Database) GetTotalMachinesCount() (int, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    var count int
    err := d.pool.QueryRow(ctx, "SELECT COUNT(*) FROM machines").Scan(&count)
    if err != nil {
        return 0, fmt.Errorf("failed to get total machines count: %v", err)
    }
    
    return count, nil
}

// ToggleMachineActivity переключает активность машины
func (d *Database) ToggleMachineActivity(machineID int, isActive bool) error {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    query := `UPDATE machines SET is_active = $2 WHERE id = $1`
    _, err := d.pool.Exec(ctx, query, machineID, isActive)
    if err != nil {
        return fmt.Errorf("failed to toggle machine activity: %v", err)
    }

    return nil
}

// GetStats возвращает общую статистику
func (d *Database) GetStats() (int64, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    var count int64
    err := d.pool.QueryRow(ctx, "SELECT COUNT(*) FROM machines").Scan(&count)
    if err != nil {
        return 0, fmt.Errorf("failed to get stats: %v", err)
    }
    
    return count, nil
}

// GetUserStats возвращает детальную статистику для конкретного пользователя
func (d *Database) GetUserStats(userID int64) (*models.MachineStats, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()

    stats := &models.MachineStats{
        ByMachineType: make(map[string]int64),
        ByPaymentType: make(map[string]int64),
    }

    // Общее количество машин
    if err := d.pool.QueryRow(ctx, "SELECT COUNT(*) FROM machines").Scan(&stats.TotalMachines); err != nil {
        return nil, fmt.Errorf("failed to get total machines: %v", err)
    }

    // Количество машин пользователя
    if err := d.pool.QueryRow(ctx, "SELECT COUNT(*) FROM machines WHERE user_id = $1", userID).
        Scan(&stats.TotalByUser); err != nil {
        // Если у пользователя нет машин, устанавливаем 0
        stats.TotalByUser = 0
    }

    // Если у пользователя есть машины, получаем детальную статистику
    if stats.TotalByUser > 0 {
        // Распределение по типам машин
        typeRows, err := d.pool.Query(ctx, 
            "SELECT machine_type, COUNT(*) FROM machines WHERE user_id = $1 GROUP BY machine_type", 
            userID)
        if err == nil {
            defer typeRows.Close()
            for typeRows.Next() {
                var machineType string
                var count int64
                if err := typeRows.Scan(&machineType, &count); err == nil {
                    stats.ByMachineType[machineType] = count
                }
            }
        }

        // Распределение по типам платежей
        paymentRows, err := d.pool.Query(ctx, `
            SELECT 
                CASE 
                    WHEN accepts_coins AND accepts_bills THEN 'Монеты и купюры'
                    WHEN accepts_coins THEN 'Только монеты'
                    WHEN accepts_bills THEN 'Только купюры'
                    ELSE 'Другое'
                    END as payment_type,
                COUNT(*)
            FROM machines 
            WHERE user_id = $1 
            GROUP BY 
                CASE 
                    WHEN accepts_coins AND accepts_bills THEN 'Монеты и купюры'
                    WHEN accepts_coins THEN 'Только монеты'
                    WHEN accepts_bills THEN 'Только купюры'
                    ELSE 'Другое'
                END
        `, userID)
        if err == nil {
            defer paymentRows.Close()
            for paymentRows.Next() {
                var paymentType string
                var count int64
                if err := paymentRows.Scan(&paymentType, &count); err == nil {
                    stats.ByPaymentType[paymentType] = count
                }
            }
        }

        // Даты первой и последней машины
        d.pool.QueryRow(ctx, `
            SELECT MIN(created_at), MAX(created_at) 
            FROM machines WHERE user_id = $1
        `, userID).Scan(&stats.FirstMachineDate, &stats.LastMachineDate)

        // Последние 5 машин
        recentRows, err := d.pool.Query(ctx, `
            SELECT id, user_id, phone_number, machine_type, location_lat, location_lon,
                   accepts_coins, accepts_bills, address, photo_url, is_active, 
                   created_at, notes
            FROM machines 
            WHERE user_id = $1 
            ORDER BY created_at DESC 
            LIMIT 5
        `, userID)
        if err == nil {
            defer recentRows.Close()
            for recentRows.Next() {
                var machine models.Machine
                if err := recentRows.Scan(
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
                    &machine.IsActive,
                    &machine.CreatedAt,
                    &machine.Notes,
                ); err == nil {
                    stats.RecentMachines = append(stats.RecentMachines, machine)
                }
            }
        }
    }

    return stats, nil
}

// GetSpecificUsersStats возвращает статистику для конкретных пользователей
func (d *Database) GetSpecificUsersStats(userIDs []int64) (map[int64]models.MachineStats, error) {
    userStats := make(map[int64]models.MachineStats)
    
    for _, userID := range userIDs {
        stats, err := d.GetUserStats(userID)
        if err == nil {
            userStats[userID] = *stats
        } else {
            // Создаем пустую статистику для пользователей без машин
            userStats[userID] = models.MachineStats{
                TotalByUser:    0,
                ByMachineType:  make(map[string]int64),
                ByPaymentType:  make(map[string]int64),
                RecentMachines: []models.Machine{},
            }
        }
    }

    return userStats, nil
}

// Close закрывает соединение с базой данных
func (d *Database) Close() {
    if d.pool != nil {
        d.pool.Close()
        fmt.Println("Database connection closed")
    }
}