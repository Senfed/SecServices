package ui

import (
	"context"

	"myapp/db"
	"myapp/models"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func LoginScreen(
	a fyne.App,
	w fyne.Window,
	userRepo *db.UserRepo,
	orderRepo *db.OrderRepo,
	logRepo *db.LogRepo,
) {
	ctx := context.Background()

	username := widget.NewEntry()
	username.SetPlaceHolder("Имя пользователя")

	password := widget.NewPasswordEntry()
	password.SetPlaceHolder("Пароль")

	login := func() {
		u, err := userRepo.Auth(ctx, username.Text, password.Text)
		if err != nil {
			dialog.ShowInformation(
				"Ошибка входа",
				"Неверный логин или пароль",
				w,
			)
			return
		}

		// Сохраняем текущего пользователя в твою модель (чтобы остальной UI не ломать)
		models.CurrentUser = &models.User{
			Username: u.Username,
			Role:     u.Role,
		}

		// Пишем лог уже в БД
		_ = logRepo.Add(ctx, u.Username, "Вошёл в систему")

		// Переход в меню (меню тоже нужно будет обновить и прокинуть репозитории дальше)
		MenuScreen(a, w, userRepo, orderRepo, logRepo)
	}

	loginBtn := widget.NewButton("Войти", login)

	username.OnSubmitted = func(string) { login() }
	password.OnSubmitted = func(string) { login() }

	form := container.NewVBox(
		widget.NewLabel("Вход в систему"),
		container.NewGridWrap(fyne.NewSize(280, 40), username),
		container.NewGridWrap(fyne.NewSize(280, 40), password),
		container.NewGridWrap(fyne.NewSize(280, 42), loginBtn),
	)

	w.SetContent(
		container.NewVBox(
			layout.NewSpacer(),
			container.NewCenter(container.NewPadded(form)),
			layout.NewSpacer(),
		),
	)
}
