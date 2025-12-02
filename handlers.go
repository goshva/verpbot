package main

import (
    "fmt"
    "log"
    "regexp"
    "strings"

    "gopkg.in/telebot.v3"
)

type BotHandler struct {
    bot      *telebot.Bot
    database *Database
    states   map[int64]*UserState
}

func NewBotHandler(bot *telebot.Bot, db *Database) *BotHandler {
    return &BotHandler{
        bot:      bot,
        database: db,
        states:   make(map[int64]*UserState),
    }
}

func (h *BotHandler) getState(userID int64) *UserState {
    if state, exists := h.states[userID]; exists {
        return state
    }
    state := &UserState{Step: StepPhoto}
    h.states[userID] = state
    return state
}

func (h *BotHandler) clearState(userID int64) {
    delete(h.states, userID)
}

func (h *BotHandler) HandleStart(c telebot.Context) error {
    userID := c.Sender().ID
    state := h.getState(userID)
    state.Step = StepPhoto
    return c.Send("Добро пожаловать! Отправьте фото автомата.")
}

func (h *BotHandler) HandlePhoto(c telebot.Context) error {
    userID := c.Sender().ID
    state := h.getState(userID)
    
    if state.Step != StepPhoto {
        return c.Send("Пожалуйста, отправьте фото автомата.")
    }
    
    photo := c.Message().Photo
    if photo == nil {
        return c.Send("Пожалуйста, отправьте фото автомата.")
    }
    
    state.PhotoURL = photo.FileID
    state.Step = StepPhone
    return c.Send("Фото получено. Введите номер телефона в формате +7XXXXXXXXXX:")
}

func (h *BotHandler) HandleText(c telebot.Context) error {
    userID := c.Sender().ID
    state := h.getState(userID)
    text := c.Text()
    
    switch state.Step {
    case StepPhone:
        return h.handlePhone(c, state, text)
    case StepMachineType:
        return h.handleMachineType(c, state, text)
    case StepPayment:
        return h.handlePayment(c, state, text)
    case StepAddress:
        return h.handleAddress(c, state, text)
    case StepConfirmation:
        return h.handleConfirmation(c, state, text)
    default:
        return c.Send("Используйте /start чтобы начать.")
    }
}

func (h *BotHandler) handlePhone(c telebot.Context, state *UserState, text string) error {
    phoneRegex := regexp.MustCompile(`^\+7\d{10}$`)
    if !phoneRegex.MatchString(text) {
        return c.Send("Неверный формат. Введите номер в формате +7XXXXXXXXXX:")
    }
    
    state.PhoneNumber = text
    state.Step = StepMachineType
    
    menu := &telebot.ReplyMarkup{}
    rows := []telebot.Row{
        {menu.Text("Напитки"), menu.Text("Еда")},
        {menu.Text("Игрушки"), menu.Text("Доставка")},
        {menu.Text("Услуги")},
    }
    menu.Reply(rows...)
    
    return c.Send("Выберите тип автомата:", menu)
}

func (h *BotHandler) handleMachineType(c telebot.Context, state *UserState, text string) error {
    validTypes := map[string]bool{
        "Напитки": true, "Еда": true, "Игрушки": true, "Доставка": true, "Услуги": true,
    }
    
    if !validTypes[text] {
        return c.Send("Выберите тип из предложенных вариантов.")
    }
    
    state.MachineType = text
    state.Step = StepLocation
    
    menu := &telebot.ReplyMarkup{}
    locBtn := menu.Location("Отправить локацию")
    menu.Reply(telebot.Row{locBtn})
    
    return c.Send("Отправьте локацию автомата:", menu)
}

func (h *BotHandler) HandleLocation(c telebot.Context) error {
    userID := c.Sender().ID
    state := h.getState(userID)
    
    if state.Step != StepLocation {
        return c.Send("Пожалуйста, отправьте локацию.")
    }
    
    location := c.Message().Location
    if location == nil {
        return c.Send("Пожалуйста, отправьте локацию.")
    }
    
    state.LocationLat = float64(location.Lat)
    state.LocationLon = float64(location.Lng)
    state.Step = StepPayment
    
    menu := &telebot.ReplyMarkup{}
    rows := []telebot.Row{
        {menu.Text("Только монеты"), menu.Text("Только купюры")},
        {menu.Text("Монеты и купюры"), menu.Text("Другое")},
    }
    menu.Reply(rows...)
    
    return c.Send("Выберите тип приема платежей:", menu)
}

func (h *BotHandler) handlePayment(c telebot.Context, state *UserState, text string) error {
    switch text {
    case "Только монеты":
        state.AcceptsCoins, state.AcceptsBills = true, false
    case "Только купюры":
        state.AcceptsCoins, state.AcceptsBills = false, true
    case "Монеты и купюры":
        state.AcceptsCoins, state.AcceptsBills = true, true
    case "Другое":
        state.AcceptsCoins, state.AcceptsBills = false, false
    default:
        return c.Send("Выберите вариант из предложенных.")
    }
    
    state.Step = StepAddress
    return c.Send("Введите адрес автомата:")
}

func (h *BotHandler) handleAddress(c telebot.Context, state *UserState, text string) error {
    if strings.TrimSpace(text) == "" {
        return c.Send("Пожалуйста, введите адрес.")
    }
    
    state.Address = text
    state.Step = StepConfirmation
    
    summary := h.createSummary(state)
    
    menu := &telebot.ReplyMarkup{}
    rows := []telebot.Row{
        {menu.Text("Да, все верно"), menu.Text("Нет, исправить")},
    }
    menu.Reply(rows...)
    
    return c.Send(fmt.Sprintf("Проверьте данные:\n\n%s\n\nВсе верно?", summary), menu)
}

func (h *BotHandler) handleConfirmation(c telebot.Context, state *UserState, text string) error {
    userID := c.Sender().ID
    
    switch text {
    case "Да, все верно":
        // Проверяем, есть ли база данных
        if h.database == nil {
            h.clearState(userID)
            return c.Send("❌ База данных не доступна. Данные не могут быть сохранены.")
        }
        
        machine := &Machine{
            UserID:       userID,
            PhoneNumber:  state.PhoneNumber,
            MachineType:  state.MachineType,
            LocationLat:  state.LocationLat,
            LocationLon:  state.LocationLon,
            AcceptsCoins: state.AcceptsCoins,
            AcceptsBills: state.AcceptsBills,
            Address:      state.Address,
            PhotoURL:     state.PhotoURL,
        }
        
        // Исправлено: правильное название метода InsertMachine
        if err := h.database.InsertMachine(machine); err != nil {
            log.Printf("Error saving machine: %v", err)
            return c.Send("Ошибка при сохранении. Попробуйте позже.")
        }
        
        h.clearState(userID)
        return c.Send("✅ Данные сохранены! Спасибо.")
        
    case "Нет, исправить":
        h.clearState(userID)
        return c.Send("Начнем заново. Отправьте фото автомата:")
        
    default:
        return c.Send("Выберите вариант из предложенных.")
    }
}

func (h *BotHandler) HandleCancel(c telebot.Context) error {
    userID := c.Sender().ID
    h.clearState(userID)
    return c.Send("Диалог отменен. Используйте /start чтобы начать.")
}

func (h *BotHandler) createSummary(state *UserState) string {
    paymentType := ""
    if state.AcceptsCoins && state.AcceptsBills {
        paymentType = "Монеты и купюры"
    } else if state.AcceptsCoins {
        paymentType = "Только монеты"
    } else if state.AcceptsBills {
        paymentType = "Только купюры"
    } else {
        paymentType = "Другое"
    }
    
    return fmt.Sprintf(
        "📞 Телефон: %s\n🏪 Тип: %s\n📍 Координаты: %.6f, %.6f\n💰 Платежи: %s\n🏠 Адрес: %s\n📸 Фото: [есть]",
        state.PhoneNumber, state.MachineType, state.LocationLat, state.LocationLon, 
        paymentType, state.Address)
}