package ui

import (
	"context"
	"fmt"
	"image/color"

	"myapp/db"
	"myapp/models"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func UsersScreen(
	w fyne.Window,
	back func(),
	userRepo *db.UserRepo,
	logRepo *db.LogRepo,
) {
	ctx := context.Background()

	list := container.NewVBox()
	scroll := container.NewVScroll(list)

	var refreshUsers func()

	addBtn := widget.NewButton("Добавить пользователя", func() {
		createUserModal(w, refreshUsers, userRepo, logRepo)
	})

	refreshUsers = func() {
		list.Objects = nil

		rows, err := userRepo.DB.Query(ctx, `
			SELECT user_id, username, role
			FROM app_users
			ORDER BY user_id
		`)
		if err != nil {
			list.Add(widget.NewLabel("Ошибка загрузки пользователей: " + err.Error()))
			list.Refresh()
			return
		}
		defer rows.Close()

		count := 0
		for rows.Next() {
			count++

			var id int
			var uname, role string
			if err := rows.Scan(&id, &uname, &role); err != nil {
				list.Add(widget.NewLabel("Ошибка чтения: " + err.Error()))
				break
			}

			row := widget.NewLabel(fmt.Sprintf("%s (%s)", uname, role))

			// Запрет редактирования роли самому себе (как было у тебя)
			isCurrent := models.CurrentUser != nil && models.CurrentUser.Username == uname

			editBtn := widget.NewButton("Редактировать", func() {
				editUserModal(w, refreshUsers, userRepo, logRepo, id, uname, role, isCurrent)
			})

			delBtn := widget.NewButton("Удалить", func() {
				if isCurrent {
					dialog.ShowInformation("Ошибка", "Нельзя удалить текущего администратора", w)
					return
				}

				dialog.ShowConfirm(
					"Удаление пользователя",
					"Вы уверены, что хотите удалить пользователя?",
					func(ok bool) {
						if !ok {
							return
						}

						actor := "unknown"
						if models.CurrentUser != nil {
							actor = models.CurrentUser.Username
						}

						// удаляем из БД
						_, err := userRepo.DB.Exec(ctx, `DELETE FROM app_users WHERE user_id = $1`, id)
						if err != nil {
							dialog.ShowInformation("Ошибка", "Не удалось удалить: "+err.Error(), w)
							return
						}

						_ = logRepo.Add(ctx, actor, "Удалил пользователя: "+uname)
						refreshUsers()
					},
					w,
				)
			})

			list.Add(container.NewHBox(row, layout.NewSpacer(), editBtn, delBtn))
		}

		if err := rows.Err(); err != nil {
			list.Add(widget.NewLabel("Ошибка обхода строк: " + err.Error()))
		}

		if count == 0 {
			list.Add(widget.NewLabel("Пользователей нет"))
		}

		list.Refresh()
	}

	refreshUsers()

	w.SetContent(container.NewBorder(
		widget.NewButton("← Назад", back),
		addBtn,
		nil,
		nil,
		scroll,
	))
}

func createUserModal(
	w fyne.Window,
	refresh func(),
	userRepo *db.UserRepo,
	logRepo *db.LogRepo,
) {
	ctx := context.Background()

	c := w.Canvas()
	block := canvas.NewRectangle(color.NRGBA{0, 0, 0, 120})
	block.Resize(c.Size())
	c.Overlays().Add(block)

	name := widget.NewEntry()
	role := widget.NewSelect([]string{"ADMIN", "CLIENT"}, func(string) {})
	role.SetSelected("CLIENT")

	pass := widget.NewPasswordEntry()
	pass.SetPlaceHolder("Пароль (обязательно)")

	var pop *widget.PopUp

	save := widget.NewButton("Создать", func() {
		if name.Text == "" || pass.Text == "" {
			return
		}

		if err := userRepo.CreateUser(ctx, name.Text, pass.Text, role.Selected); err != nil {
			dialog.ShowInformation("Ошибка", "Не удалось создать пользователя: "+err.Error(), w)
			return
		}

		actor := "unknown"
		if models.CurrentUser != nil {
			actor = models.CurrentUser.Username
		}
		_ = logRepo.Add(ctx, actor, "Создал пользователя: "+name.Text+" ("+role.Selected+")")

		refresh()
		pop.Hide()
		c.Overlays().Remove(block)
	})

	cancel := widget.NewButton("Отмена", func() {
		pop.Hide()
		c.Overlays().Remove(block)
	})

	content := container.NewPadded(
		container.NewVBox(
			widget.NewLabel("Новый пользователь"),
			widget.NewForm(
				widget.NewFormItem("Имя", container.NewGridWrap(fyne.NewSize(300, 40), name)),
				widget.NewFormItem("Пароль", container.NewGridWrap(fyne.NewSize(300, 40), pass)),
				widget.NewFormItem("Роль", role),
			),
			container.NewHBox(cancel, layout.NewSpacer(), save),
		),
	)

	pop = widget.NewModalPopUp(content, c)
	pop.Show()
}

func editUserModal(
	w fyne.Window,
	refresh func(),
	userRepo *db.UserRepo,
	logRepo *db.LogRepo,
	userID int,
	oldName string,
	oldRole string,
	isCurrent bool,
) {
	ctx := context.Background()

	c := w.Canvas()
	block := canvas.NewRectangle(color.NRGBA{0, 0, 0, 120})
	block.Resize(c.Size())
	c.Overlays().Add(block)

	name := widget.NewEntry()
	name.SetText(oldName)

	role := widget.NewSelect([]string{"ADMIN", "CLIENT"}, func(string) {})
	role.SetSelected(oldRole)

	if isCurrent {
		role.Disable()
	}

	var pop *widget.PopUp

	save := widget.NewButton("Сохранить", func() {
		if name.Text == "" {
			return
		}

		actor := "unknown"
		if models.CurrentUser != nil {
			actor = models.CurrentUser.Username
		}

		newName := name.Text
		newRole := role.Selected

		apply := func() {
			// обновляем в БД
			_, err := userRepo.DB.Exec(ctx, `
				UPDATE app_users
				SET username = $2, role = $3
				WHERE user_id = $1
			`, userID, newName, newRole)
			if err != nil {
				dialog.ShowInformation("Ошибка", "Не удалось сохранить: "+err.Error(), w)
				return
			}

			// если редактировали себя и сменили username — обновим models.CurrentUser
			if models.CurrentUser != nil && models.CurrentUser.Username == oldName {
				models.CurrentUser.Username = newName
				models.CurrentUser.Role = newRole
			}

			_ = logRepo.Add(
				ctx,
				actor,
				"Отредактировал пользователя: "+oldName+" → "+newName+" | "+oldRole+" → "+newRole,
			)

			refresh()
			pop.Hide()
			c.Overlays().Remove(block)
		}

		// подтверждение, если меняется роль
		if oldRole != newRole {
			dialog.ShowConfirm(
				"Подтверждение",
				"Вы уверены, что хотите изменить роль пользователя?",
				func(ok bool) {
					if ok {
						apply()
					}
				},
				w,
			)
			return
		}

		apply()
	})

	cancel := widget.NewButton("Отмена", func() {
		pop.Hide()
		c.Overlays().Remove(block)
	})

	content := container.NewPadded(
		container.NewVBox(
			widget.NewLabel("Редактирование пользователя"),
			widget.NewForm(
				widget.NewFormItem("Имя", container.NewGridWrap(fyne.NewSize(300, 40), name)),
				widget.NewFormItem("Роль", role),
			),
			container.NewHBox(cancel, layout.NewSpacer(), save),
		),
	)

	pop = widget.NewModalPopUp(content, c)
	pop.Show()
}
