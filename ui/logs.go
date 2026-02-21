package ui

import (
	"context"
	"fmt"

	"myapp/db"
	"myapp/models"
	"myapp/services"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func LogsScreen(
	w fyne.Window,
	back func(),
	logRepo *db.LogRepo,
) {
	if !services.IsAdmin(models.CurrentUser) {
		w.SetContent(
			container.NewCenter(
				container.NewVBox(
					widget.NewLabel("Доступ запрещён"),
					widget.NewButton("← Назад", back),
				),
			),
		)
		return
	}

	ctx := context.Background()

	list := container.NewVBox()
	scroll := container.NewVScroll(list)

	refresh := func() {
		list.Objects = nil

		entries, err := logRepo.List(ctx, 500)
		if err != nil {
			list.Add(widget.NewLabel("Ошибка загрузки логов: " + err.Error()))
			list.Refresh()
			return
		}

		if len(entries) == 0 {
			list.Add(widget.NewLabel("Логов пока нет"))
			list.Refresh()
			return
		}

		for _, e := range entries {
			// Красивый формат времени
			t := e.CreatedAt
			// если время без timezone в UI смотрится странно — можно локализовать:
			// t = t.In(time.Local)

			list.Add(widget.NewLabel(
				fmt.Sprintf("%s | %s | %s",
					t.Format("2006-01-02 15:04:05"),
					e.Actor,
					e.Action,
				),
			))
		}
		list.Refresh()
	}

	refresh()

	w.SetContent(
		container.NewBorder(
			widget.NewButton("← Назад", back),
			container.NewHBox(layout.NewSpacer(), widget.NewButton("Обновить", refresh)),
			nil,
			nil,
			scroll,
		),
	)
}
