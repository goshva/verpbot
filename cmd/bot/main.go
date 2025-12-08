package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"verpbot/internal/database"
	"verpbot/internal/handlers"

	"github.com/joho/godotenv"
	"gopkg.in/telebot.v3"
)

func main() {
	// Загружаем переменные окружения
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	fmt.Println("🚀 Starting Telegram Bot...")

	// Инициализируем базу данных
	var db *database.Database
	db, err := database.NewDatabase()
	if err != nil {
		log.Printf("⚠️  Database connection failed: %v", err)
		log.Printf("⚠️  Bot will start without database functionality")
	} else {
		defer db.Close()
		fmt.Println("✅ Database connected successfully")
	}

	// Получаем токен бота
	botToken := os.Getenv("BOT_TOKEN")
	if botToken == "" {
		log.Fatal("❌ BOT_TOKEN is required in .env file")
	}

	fmt.Println("🤖 Initializing bot...")

	// Создаем настройки бота с polling
	botSettings := telebot.Settings{
		Token:  botToken,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
		OnError: func(err error, ctx telebot.Context) {
			log.Printf("Bot error: %v (User: %d)", err, ctx.Sender().ID)
		},
	}

	// Создаем бота
	bot, err := telebot.NewBot(botSettings)
	if err != nil {
		log.Fatalf("❌ Bot creation failed: %v", err)
	}

	fmt.Printf("✅ Bot initialized: @%s\n", bot.Me.Username)

	// Создаем обработчик
	handler := handlers.NewBotHandler(bot, db)

	// Регистрируем обработчики
	bot.Handle("/start", handler.HandleStart)
	bot.Handle("/cancel", handler.HandleCancel)
	bot.Handle("/stats", handler.HandleStats)
	bot.Handle("/userstats", handler.HandleUserStats)
	
	// Команды для админов (будут обрабатываться через текстовые кнопки)
	bot.Handle("/admin", handler.HandleAdminList)
	
	bot.Handle(telebot.OnPhoto, handler.HandlePhoto)
	bot.Handle(telebot.OnLocation, handler.HandleLocation)
	bot.Handle(telebot.OnText, handler.HandleText)
	bot.Handle(telebot.OnCallback, handler.HandleCallback) // Добавляем обработчик callback

	// Устанавливаем команды бота для меню
	bot.SetCommands([]telebot.Command{
		{Text: "start", Description: "Начать добавление автомата"},
		{Text: "stats", Description: "Моя статистика"},
		{Text: "cancel", Description: "Отменить текущее действие"},
		{Text: "admin", Description: "Админ-панель (для администраторов)"},
	})

	fmt.Println("✅ Bot handlers registered")
	fmt.Println("🎉 Bot is ready! Press Ctrl+C to stop.")

	// Запускаем бота в отдельной горутине
	go func() {
		fmt.Println("🔄 Starting bot polling...")
		bot.Start()
	}()

	// Ожидаем сигнал завершения
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n🛑 Shutdown signal received, stopping bot...")
	bot.Stop()
	fmt.Println("👋 Bot stopped gracefully")
}