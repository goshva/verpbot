package handlers

import (
    "fmt"
    "log"
    "regexp"
    "strconv"
    "strings"
    "time"

    "verpbot/internal/database"
    "verpbot/internal/models"

    "gopkg.in/telebot.v3"
)

// BotHandler структура для обработчиков бота
type BotHandler struct {
    bot         *telebot.Bot
    database    *database.Database
    states      map[int64]*models.UserState
    adminStates map[int64]*models.AdminState
}

// NewBotHandler создает новый обработчик бота
func NewBotHandler(bot *telebot.Bot, db *database.Database) *BotHandler {
    return &BotHandler{
        bot:         bot,
        database:    db,
        states:      make(map[int64]*models.UserState),
        adminStates: make(map[int64]*models.AdminState),
    }
}

func (h *BotHandler) getState(userID int64) *models.UserState {
    if state, exists := h.states[userID]; exists {
        return state
    }
    state := &models.UserState{Step: models.StepPhoto}
    h.states[userID] = state
    return state
}

func (h *BotHandler) getAdminState(userID int64) *models.AdminState {
    if state, exists := h.adminStates[userID]; exists {
        return state
    }
    state := &models.AdminState{CurrentPage: 0, CurrentMachineID: 0}
    h.adminStates[userID] = state
    return state
}

func (h *BotHandler) clearState(userID int64) {
    delete(h.states, userID)
}

func (h *BotHandler) clearAdminState(userID int64) {
    delete(h.adminStates, userID)
}

func (h *BotHandler) HandleStart(c telebot.Context) error {
    userID := c.Sender().ID
    
    if models.AdminUsers[userID] {
        return h.showAdminMenu(c)
    }
    
    state := h.getState(userID)
    state.Step = models.StepPhoto
    return c.Send("Добро пожаловать! Отправьте фото автомата.")
}

// showAdminMenu показывает меню админа
func (h *BotHandler) showAdminMenu(c telebot.Context) error {
    menu := &telebot.ReplyMarkup{ResizeKeyboard: true}
    
    btnList := menu.Text("📋 Список автоматов")
    btnStats := menu.Text("📊 Статистика")
    btnUserStats := menu.Text("👥 Статистика пользователей")
    btnAddMachine := menu.Text("➕ Добавить автомат")
    
    menu.Reply(
        menu.Row(btnList),
        menu.Row(btnStats, btnUserStats),
        menu.Row(btnAddMachine),
    )
    
    return c.Send("👑 Администраторское меню:", menu)
}

// HandleAdminList обрабатывает список автоматов для админа
func (h *BotHandler) HandleAdminList(c telebot.Context) error {
    userID := c.Sender().ID
    
    if !models.AdminUsers[userID] {
        return c.Send("⛔ У вас нет прав доступа.")
    }
    
    adminState := h.getAdminState(userID)
    adminState.CurrentPage = 0
    adminState.Action = "list"
    
    return h.showMachinesList(c, 0)
}

// showMachinesList показывает список автоматов
func (h *BotHandler) showMachinesList(c telebot.Context, page int) error {
    if h.database == nil {
        return c.Send("❌ База данных не доступна.")
    }
    
    limit := 10
    offset := page * limit
    
    machines, err := h.database.GetAllMachines(limit, offset)
    if err != nil {
        log.Printf("Error getting machines: %v", err)
        return c.Send("Ошибка при получении списка автоматов.")
    }
    
    if len(machines) == 0 {
        return c.Send("📭 Нет автоматов в базе данных.")
    }
    
    totalCount, err := h.database.GetTotalMachinesCount()
    if err != nil {
        totalCount = 0
    }
    
    var response strings.Builder
    response.WriteString(fmt.Sprintf("📋 Список автоматов (страница %d):\n\n", page+1))
    
    menu := &telebot.ReplyMarkup{}
    var rows []telebot.Row
    
    for i, machine := range machines {
        status := "✅"
        if !machine.IsActive {
            status = "⭕"
        }
        
        response.WriteString(fmt.Sprintf("%s %d. ID%d: %s\n", 
            status, i+1, machine.ID, machine.MachineType))
        response.WriteString(fmt.Sprintf("   📍 %s\n", machine.Address))
        response.WriteString(fmt.Sprintf("   👤 Пользователь: %d\n", machine.UserID))
        
        btn := menu.Data(fmt.Sprintf("%d. ID%d", i+1, machine.ID), "machine_detail", fmt.Sprintf("%d", machine.ID))
        if i%2 == 0 {
            rows = append(rows, telebot.Row{btn})
        } else {
            if len(rows) > 0 {
                rows[len(rows)-1] = append(rows[len(rows)-1], btn)
            }
        }
    }
    
    response.WriteString(fmt.Sprintf("\nВсего автоматов: %d", totalCount))
    
    var navButtons []telebot.Btn
    if page > 0 {
        prevBtn := menu.Data("◀️ Назад", "list_prev", fmt.Sprintf("%d", page-1))
        navButtons = append(navButtons, prevBtn)
    }
    
    if offset+limit < totalCount {
        nextBtn := menu.Data("Вперед ▶️", "list_next", fmt.Sprintf("%d", page+1))
        navButtons = append(navButtons, nextBtn)
    }
    
    if len(navButtons) > 0 {
        rows = append(rows, telebot.Row(navButtons))
    }
    
    backBtn := menu.Data("🔙 Назад в меню", "admin_menu")
    rows = append(rows, telebot.Row{backBtn})
    
    menu.Inline(rows...)
    
    return c.Send(response.String(), menu)
}

// showMachineDetail показывает детальную информацию об автомате
func (h *BotHandler) showMachineDetail(c telebot.Context, machineID int) error {
    machine, err := h.database.GetMachineByID(machineID)
    if err != nil {
        return c.Send("❌ Не удалось найти автомат.")
    }
    
    var response strings.Builder
    
    status := "✅ Активен"
    if !machine.IsActive {
        status = "⭕ Неактивен"
    }
    
    response.WriteString(fmt.Sprintf("🏪 Автомат ID%d\n", machine.ID))
    response.WriteString(fmt.Sprintf("Статус: %s\n", status))
    response.WriteString(fmt.Sprintf("Тип: %s\n", machine.MachineType))
    response.WriteString(fmt.Sprintf("Адрес: %s\n", machine.Address))
    response.WriteString(fmt.Sprintf("Координаты: %.6f, %.6f\n", machine.LocationLat, machine.LocationLon))
    response.WriteString(fmt.Sprintf("📞 Телефон: %s\n", machine.PhoneNumber))
    
    response.WriteString(fmt.Sprintf("Платежи: "))
    if machine.AcceptsCoins && machine.AcceptsBills {
        response.WriteString("Монеты и купюры\n")
    } else if machine.AcceptsCoins {
        response.WriteString("Только монеты\n")
    } else if machine.AcceptsBills {
        response.WriteString("Только купюры\n")
    } else {
        response.WriteString("Другое\n")
    }
    
    response.WriteString(fmt.Sprintf("👤 Пользователь: %d\n", machine.UserID))
    response.WriteString(fmt.Sprintf("📅 Добавлен: %s\n", machine.CreatedAt.Format("02.01.2006 15:04")))
    
    if machine.Notes != "" {
        response.WriteString(fmt.Sprintf("📝 Заметки: %s\n", machine.Notes))
    }
    
    menu := &telebot.ReplyMarkup{}
    var rows []telebot.Row
    
    toggleBtnText := "⭕ Деактивировать"
    if !machine.IsActive {
        toggleBtnText = "✅ Активировать"
    }
    toggleBtn := menu.Data(toggleBtnText, "toggle_machine", fmt.Sprintf("%d", machineID))
    
    notesBtn := menu.Data("📝 Добавить заметку", "add_note", fmt.Sprintf("%d", machineID))
    
    rows = append(rows, telebot.Row{toggleBtn})
    rows = append(rows, telebot.Row{notesBtn})
    
    backBtn := menu.Data("🔙 Назад к списку", "back_to_list")
    rows = append(rows, telebot.Row{backBtn})
    
    menu.Inline(rows...)
    
    return c.Send(response.String(), menu)
}

// HandleStats для всех пользователей
func (h *BotHandler) HandleStats(c telebot.Context) error {
    if h.database == nil {
        return c.Send("❌ База данных не доступна.")
    }

    userID := c.Sender().ID
    
    stats, err := h.database.GetUserStats(userID)
    if err != nil {
        log.Printf("Error getting user stats: %v", err)
        return c.Send("Ошибка при получении статистики.")
    }

    response := h.formatUserStats(userID, stats, false)
    return c.Send(response)
}

// HandleUserStats для админов
func (h *BotHandler) HandleUserStats(c telebot.Context) error {
    userID := c.Sender().ID
    
    if !models.AdminUsers[userID] {
        return c.Send("⛔ У вас нет прав доступа к этой команде.")
    }

    if h.database == nil {
        return c.Send("❌ База данных не доступна.")
    }

    specificUserIDs := []int64{190404167, 5163211996}
    
    userStats, err := h.database.GetSpecificUsersStats(specificUserIDs)
    if err != nil {
        log.Printf("Error getting specific users stats: %v", err)
        return c.Send("Ошибка при получении статистики.")
    }

    response := "📊 СТАТИСТИКА ПО КОНКРЕТНЫМ ПОЛЬЗОВАТЕЛЯМ\n\n"
    
    for _, targetUserID := range specificUserIDs {
        stats, exists := userStats[targetUserID]
        
        response += fmt.Sprintf("👤 Пользователь: %d\n", targetUserID)
        
        if exists && stats.TotalByUser > 0 {
            response += h.formatUserStats(targetUserID, &stats, true)
        } else {
            response += "📭 Нет добавленных автоматов\n"
        }
        
        response += "\n" + strings.Repeat("-", 30) + "\n\n"
    }
    
    var totalMachines int64
    for _, stats := range userStats {
        totalMachines += stats.TotalByUser
    }
    
    response += fmt.Sprintf("ИТОГО по выбранным пользователям: %d автоматов\n", totalMachines)
    response += fmt.Sprintf("\nОбновлено: %s", time.Now().Format("02.01.2006 15:04:05"))
    
    return c.Send(response)
}

// formatUserStats форматирует статистику пользователя
func (h *BotHandler) formatUserStats(userID int64, stats *models.MachineStats, isAdminView bool) string {
    var response string
    
    if isAdminView {
        response = fmt.Sprintf("👤 Пользователь ID: %d\n", userID)
    }
    
    response += fmt.Sprintf("📊 Статистика:\n")
    response += fmt.Sprintf("   Всего автоматов: %d\n", stats.TotalByUser)
    
    if stats.TotalMachines > 0 {
        percentage := float64(stats.TotalByUser) / float64(stats.TotalMachines) * 100
        response += fmt.Sprintf("   Доля от общего числа: %.1f%%\n", percentage)
    }
    
    if !stats.FirstMachineDate.IsZero() && !stats.LastMachineDate.IsZero() {
        response += fmt.Sprintf("   Первый автомат: %s\n", 
            stats.FirstMachineDate.Format("02.01.2006"))
        response += fmt.Sprintf("   Последний автомат: %s\n", 
            stats.LastMachineDate.Format("02.01.2006"))
        
        daysBetween := stats.LastMachineDate.Sub(stats.FirstMachineDate).Hours() / 24
        if daysBetween > 0 {
            response += fmt.Sprintf("   Период активности: %.0f дней\n", daysBetween)
        }
    }
    
    if len(stats.ByMachineType) > 0 {
        response += "\nПо типам автоматов:\n"
        for machineType, count := range stats.ByMachineType {
            percentage := float64(count) / float64(stats.TotalByUser) * 100
            response += fmt.Sprintf("   • %s: %d (%.1f%%)\n", 
                machineType, count, percentage)
        }
    }
    
    if len(stats.ByPaymentType) > 0 {
        response += "\nПо типам платежей:\n"
        for paymentType, count := range stats.ByPaymentType {
            percentage := float64(count) / float64(stats.TotalByUser) * 100
            response += fmt.Sprintf("   • %s: %d (%.1f%%)\n", 
                paymentType, count, percentage)
        }
    }
    
    if len(stats.RecentMachines) > 0 {
        response += fmt.Sprintf("\nПоследние %d автоматов:\n", 
            len(stats.RecentMachines))
        for i, machine := range stats.RecentMachines {
            status := "✅"
            if !machine.IsActive {
                status = "⭕"
            }
            
            response += fmt.Sprintf("%d. %s ID %d - %s\n", 
                i+1, status, machine.ID, machine.MachineType)
            response += fmt.Sprintf("   📍 %s\n", machine.Address)
            response += fmt.Sprintf("   🕐 %s\n\n", 
                machine.CreatedAt.Format("02.01.2006 15:04"))
        }
    }
    
    return response
}

// Обработчики для обычных пользователей
func (h *BotHandler) HandlePhoto(c telebot.Context) error {
    userID := c.Sender().ID
    state := h.getState(userID)
    
    if state.Step != models.StepPhoto {
        return c.Send("Пожалуйста, отправьте фото автомата.")
    }
    
    photo := c.Message().Photo
    if photo == nil {
        return c.Send("Пожалуйста, отправьте фото автомата.")
    }
    
    state.PhotoURL = photo.FileID
    state.Step = models.StepPhone
    return c.Send("Фото получено. Введите номер телефона в формате +7XXXXXXXXXX:")
}

func (h *BotHandler) HandleText(c telebot.Context) error {
    userID := c.Sender().ID
    
    if models.AdminUsers[userID] {
        switch c.Text() {
        case "📋 Список автоматов":
            return h.HandleAdminList(c)
        case "📊 Статистика":
            return h.HandleStats(c)
        case "👥 Статистика пользователей":
            return h.HandleUserStats(c)
        case "➕ Добавить автомат":
            state := h.getState(userID)
            state.Step = models.StepPhoto
            return c.Send("Отправьте фото автомата.")
        }
    }
    
    state := h.getState(userID)
    text := c.Text()
    
    switch state.Step {
    case models.StepPhone:
        return h.handlePhone(c, state, text)
    case models.StepMachineType:
        return h.handleMachineType(c, state, text)
    case models.StepPayment:
        return h.handlePayment(c, state, text)
    case models.StepAddress:
        return h.handleAddress(c, state, text)
    case models.StepConfirmation:
        return h.handleConfirmation(c, state, text)
    default:
        return c.Send("Используйте /start чтобы начать.")
    }
}

func (h *BotHandler) handlePhone(c telebot.Context, state *models.UserState, text string) error {
    phoneRegex := regexp.MustCompile(`^\+7\d{10}$`)
    if !phoneRegex.MatchString(text) {
        return c.Send("Неверный формат. Введите номер в формате +7XXXXXXXXXX:")
    }
    
    state.PhoneNumber = text
    state.Step = models.StepMachineType
    
    menu := &telebot.ReplyMarkup{}
    rows := []telebot.Row{
        {menu.Text("Напитки"), menu.Text("Еда")},
        {menu.Text("Игрушки"), menu.Text("Доставка")},
        {menu.Text("Услуги")},
    }
    menu.Reply(rows...)
    
    return c.Send("Выберите тип автомата:", menu)
}

func (h *BotHandler) handleMachineType(c telebot.Context, state *models.UserState, text string) error {
    validTypes := map[string]bool{
        "Напитки": true, "Еда": true, "Игрушки": true, "Доставка": true, "Услуги": true,
    }
    
    if !validTypes[text] {
        return c.Send("Выберите тип из предложенных вариантов.")
    }
    
    state.MachineType = text
    state.Step = models.StepLocation
    
    menu := &telebot.ReplyMarkup{}
    locBtn := menu.Location("Отправить локацию")
    menu.Reply(telebot.Row{locBtn})
    
    return c.Send("Отправьте локацию автомата:", menu)
}

func (h *BotHandler) HandleLocation(c telebot.Context) error {
    userID := c.Sender().ID
    state := h.getState(userID)
    
    if state.Step != models.StepLocation {
        return c.Send("Пожалуйста, отправьте локацию.")
    }
    
    location := c.Message().Location
    if location == nil {
        return c.Send("Пожалуйста, отправьте локацию.")
    }
    
    state.LocationLat = float64(location.Lat)
    state.LocationLon = float64(location.Lng)
    state.Step = models.StepPayment
    
    menu := &telebot.ReplyMarkup{}
    rows := []telebot.Row{
        {menu.Text("Только монеты"), menu.Text("Только купюры")},
        {menu.Text("Монеты и купюры"), menu.Text("Другое")},
    }
    menu.Reply(rows...)
    
    return c.Send("Выберите тип приема платежей:", menu)
}

func (h *BotHandler) handlePayment(c telebot.Context, state *models.UserState, text string) error {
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
    
    state.Step = models.StepAddress
    return c.Send("Введите адрес автомата:")
}

func (h *BotHandler) handleAddress(c telebot.Context, state *models.UserState, text string) error {
    if strings.TrimSpace(text) == "" {
        return c.Send("Пожалуйста, введите адрес.")
    }
    
    state.Address = text
    state.Step = models.StepConfirmation
    
    summary := h.createSummary(state)
    
    menu := &telebot.ReplyMarkup{}
    rows := []telebot.Row{
        {menu.Text("Да, все верно"), menu.Text("Нет, исправить")},
    }
    menu.Reply(rows...)
    
    return c.Send(fmt.Sprintf("Проверьте данные:\n\n%s\n\nВсе верно?", summary), menu)
}

func (h *BotHandler) handleConfirmation(c telebot.Context, state *models.UserState, text string) error {
    userID := c.Sender().ID
    
    switch text {
    case "Да, все верно":
        if h.database == nil {
            h.clearState(userID)
            return c.Send("❌ База данных не доступна. Данные не могут быть сохранены.")
        }
        
        if !h.database.IsAlive() {
            h.clearState(userID)
            return c.Send("❌ Соединение с базой данных потеряно. Попробуйте позже.")
        }
        
        machine := &models.Machine{
            UserID:       userID,
            PhoneNumber:  state.PhoneNumber,
            MachineType:  state.MachineType,
            LocationLat:  state.LocationLat,
            LocationLon:  state.LocationLon,
            AcceptsCoins: state.AcceptsCoins,
            AcceptsBills: state.AcceptsBills,
            Address:      state.Address,
            PhotoURL:     state.PhotoURL,
            IsActive:     true,
        }
        
        var err error
        for i := 0; i < 3; i++ {
            if err = h.database.InsertMachine(machine); err == nil {
                break
            }
            
            log.Printf("Retry %d: Error saving machine: %v", i+1, err)
            if i < 2 {
                time.Sleep(time.Duration(i+1) * time.Second)
            }
        }
        
        if err != nil {
            log.Printf("Final error saving machine: %v", err)
            h.clearState(userID)
            return c.Send("❌ Ошибка при сохранении. Попробуйте позже.")
        }
        
        h.clearState(userID)
        return c.Send(fmt.Sprintf("✅ Данные сохранены! ID автомата: %d", machine.ID))
        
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
    h.clearAdminState(userID)
    return c.Send("Диалог отменен. Используйте /start чтобы начать.")
}

func (h *BotHandler) createSummary(state *models.UserState) string {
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

// HandleCallback обрабатывает инлайн-кнопки
func (h *BotHandler) HandleCallback(c telebot.Context) error {
    userID := c.Sender().ID
    
    if !models.AdminUsers[userID] {
        return c.Respond(&telebot.CallbackResponse{
            Text: "У вас нет прав доступа.",
        })
    }
    
    data := c.Callback().Data
    parts := strings.Split(data, "_")
    
    switch {
    case len(parts) >= 3 && parts[0] == "machine" && parts[1] == "detail":
        machineID, _ := strconv.Atoi(parts[2])
        return h.showMachineDetail(c, machineID)
        
    case len(parts) >= 3 && parts[0] == "list" && parts[1] == "prev":
        page, _ := strconv.Atoi(parts[2])
        return h.showMachinesList(c, page)
        
    case len(parts) >= 3 && parts[0] == "list" && parts[1] == "next":
        page, _ := strconv.Atoi(parts[2])
        return h.showMachinesList(c, page)
        
    case len(parts) >= 3 && parts[0] == "back" && parts[1] == "to" && parts[2] == "list":
        adminState := h.getAdminState(userID)
        return h.showMachinesList(c, adminState.CurrentPage)
        
    case len(parts) >= 2 && parts[0] == "admin" && parts[1] == "menu":
        h.clearAdminState(userID)
        return h.showAdminMenu(c)
        
    case len(parts) >= 3 && parts[0] == "toggle" && parts[1] == "machine":
        machineID, _ := strconv.Atoi(parts[2])
        return h.toggleMachineActivity(c, machineID)
        
    case len(parts) >= 3 && parts[0] == "add" && parts[1] == "note":
        machineID, _ := strconv.Atoi(parts[2])
        return h.addMachineNote(c, machineID)
        
    default:
        return h.showAdminMenu(c)
    }
}

// toggleMachineActivity переключает активность автомата
func (h *BotHandler) toggleMachineActivity(c telebot.Context, machineID int) error {
    machine, err := h.database.GetMachineByID(machineID)
    if err != nil {
        return c.Send("❌ Не удалось найти автомат.")
    }
    
    newStatus := !machine.IsActive
    err = h.database.ToggleMachineActivity(machineID, newStatus)
    if err != nil {
        log.Printf("Error toggling machine activity: %v", err)
        return c.Send("❌ Ошибка при изменении статуса.")
    }
    
    statusText := "активирован"
    if !newStatus {
        statusText = "деактивирован"
    }
    
    c.Send(fmt.Sprintf("✅ Автомат ID%d %s.", machineID, statusText))
    
    return h.showMachineDetail(c, machineID)
}

// addMachineNote добавляет заметку к автомату
func (h *BotHandler) addMachineNote(c telebot.Context, machineID int) error {
    userID := c.Sender().ID
    adminState := h.getAdminState(userID)
    adminState.CurrentMachineID = machineID
    adminState.Action = "add_note"
    
    state := h.getState(userID)
    state.Step = models.StepCallNotes
    
    c.Send("Введите заметку для автомата:")
    return c.Respond()
}