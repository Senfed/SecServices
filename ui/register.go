package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func RegisterScreen(app fyne.App, w fyne.Window, back func()) {
	username := widget.NewEntry()
	password := widget.NewPasswordEntry()

	registerBtn := widget.NewButton("РЕГИСТРАЦИЯ", func() {
		// TODO: сохранить пользователя
		back()
	})

	backBtn := widget.NewButton("НАЗАД", back)

	w.SetContent(container.NewCenter(
		container.NewVBox(
			widget.NewLabel("СОЗДАТЬ АККАУНТ"),
			username,
			password,
			registerBtn,
			backBtn,
		),
	))
}
