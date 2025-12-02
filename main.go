package main

import (
    "log"
    "os"
    "time"

    "github.com/joho/godotenv"
    "gopkg.in/telebot.v3"
)

func main() {
    godotenv.Load()
    
    db, err := NewDatabase()
    if err != nil {
        log.Printf("Warning: Database connection failed: %v", err)
        log.Printf("Bot will start without database functionality")
    } else {
        defer db.Close()
        log.Println("Database connected successfully")
    }
    
    botToken := os.Getenv("BOT_TOKEN")
    if botToken == "" {
        log.Fatal("BOT_TOKEN is required in .env file")
    }
    
    botSettings := telebot.Settings{
        Token:  botToken,
        Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
    }
    
    bot, err := telebot.NewBot(botSettings)
    if err != nil {
        log.Fatalf("Bot creation failed: %v", err)
    }
    
    handler := NewBotHandler(bot, db)
    
    bot.Handle("/start", handler.HandleStart)
    bot.Handle("/cancel", handler.HandleCancel)
    bot.Handle(telebot.OnPhoto, handler.HandlePhoto)
    bot.Handle(telebot.OnLocation, handler.HandleLocation)
    bot.Handle(telebot.OnText, handler.HandleText)
    
    log.Println("Bot started successfully!")
    bot.Start()
}
