package ui

import (
	"context"

	"myapp/db"
	"myapp/models"
	"myapp/services"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func MenuScreen(
	a fyne.App,
	w fyne.Window,
	userRepo *db.UserRepo,
	orderRepo *db.OrderRepo,
	logRepo *db.LogRepo,
) {
	ctx := context.Background()

	ordersBtn := widget.NewButton("Заказы", func() {
		OrdersScreen(w, func() {
			MenuScreen(a, w, userRepo, orderRepo, logRepo)
		}, orderRepo, logRepo)
	})

	usersBtn := widget.NewButton("Пользователи", func() {
		UsersScreen(w, func() {
			MenuScreen(a, w, userRepo, orderRepo, logRepo)
		}, userRepo, logRepo)
	})

	logsBtn := widget.NewButton("Логи действий", func() {
		LogsScreen(w, func() {
			MenuScreen(a, w, userRepo, orderRepo, logRepo)
		}, logRepo)
	})

	logoutBtn := widget.NewButton("Выйти", func() {
		if models.CurrentUser != nil {
			_ = logRepo.Add(ctx, models.CurrentUser.Username, "Вышел из системы")
		}
		models.CurrentUser = nil
		LoginScreen(a, w, userRepo, orderRepo, logRepo)
	})

	box := container.NewVBox(
		widget.NewLabel("Главное меню"),
		ordersBtn,
	)

	if services.IsAdmin(models.CurrentUser) {
		box.Add(usersBtn)
		box.Add(logsBtn)
	}

	box.Add(logoutBtn)

	w.SetContent(container.NewCenter(box))
}
