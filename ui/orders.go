package ui

import (
	"context"
	"fmt"
	"image/color"
	"time"

	"myapp/db"
	"myapp/models"
	"myapp/services"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

const dateLayout = "2006-01-02"

func OrdersScreen(
	w fyne.Window,
	back func(),
	orderRepo *db.OrderRepo,
	logRepo *db.LogRepo,
) {
	ctx := context.Background()

	list := container.NewVBox()
	scroll := container.NewVScroll(list)

	var refresh func()
	refresh = func() {
		list.Objects = nil

		orders, err := orderRepo.List(ctx)
		if err != nil {
			list.Add(widget.NewLabel("Ошибка загрузки заказов: " + err.Error()))
			list.Refresh()
			return
		}

		if len(orders) == 0 {
			list.Add(widget.NewLabel("Заказов нет"))
			list.Refresh()
			return
		}

		for i := range orders {
			o := orders[i] // db.OrderView

			endDate := "—"
			if o.EndDate != nil && !o.EndDate.IsZero() {
				endDate = o.EndDate.Format(dateLayout)
			}

			row := widget.NewLabel(
				fmt.Sprintf(
					"%s — %s | %s | %s → %s (%s)",
					o.Title,
					o.Description,
					o.Status,
					o.StartDate.Format(dateLayout),
					endDate,
					o.ClientName,
				),
			)

			if services.CanEditOrder(models.CurrentUser) {
				// локальная копия для модалки (чтобы удобно передавать указатель)
				local := o

				edit := widget.NewButton("Редактировать", func() {
					editOrderModal(w, &local, refresh, orderRepo, logRepo)
				})

				// Удаление: оставляем только для завершённых, как было раньше
				if o.Status == string(models.StatusDone) {
					del := widget.NewButton("Удалить", func() {
						dialog.ShowConfirm(
							"Удаление заказа",
							"Удалить завершённый заказ?",
							func(ok bool) {
								if !ok {
									return
								}

								actor := "unknown"
								if models.CurrentUser != nil {
									actor = models.CurrentUser.Username
								}

								// Удаляем из БД напрямую (быстро и работает).
								_, err := orderRepo.DB.Exec(ctx, `DELETE FROM orders WHERE order_id = $1`, o.OrderID)
								if err != nil {
									dialog.ShowInformation("Ошибка", "Не удалось удалить заказ: "+err.Error(), w)
									return
								}

								_ = logRepo.Add(ctx, actor, "Удалил завершённый заказ: "+o.Title)
								refresh()
							},
							w,
						)
					})

					list.Add(container.NewHBox(row, layout.NewSpacer(), edit, del))
				} else {
					list.Add(container.NewHBox(row, layout.NewSpacer(), edit))
				}
			} else {
				list.Add(row)
			}
		}

		list.Refresh()
	}

	refresh()

	var bottom fyne.CanvasObject = layout.NewSpacer()
	if services.CanCreateOrder(models.CurrentUser) {
		bottom = widget.NewButton("Создать заказ", func() {
			createOrderModal(w, refresh, orderRepo, logRepo)
		})
	}

	w.SetContent(
		container.NewBorder(
			widget.NewButton("← Назад", back),
			bottom,
			nil,
			nil,
			scroll,
		),
	)
}

// ================= CREATE ORDER =================
func createOrderModal(
	w fyne.Window,
	refresh func(),
	orderRepo *db.OrderRepo,
	logRepo *db.LogRepo,
) {
	ctx := context.Background()

	c := w.Canvas()
	block := canvas.NewRectangle(color.NRGBA{0, 0, 0, 120})
	block.Resize(c.Size())
	c.Overlays().Add(block)

	title := widget.NewEntry()
	desc := widget.NewMultiLineEntry()

	startDate := time.Now()

	var pop *widget.PopUp

	save := widget.NewButton("Создать", func() {
		if title.Text == "" {
			return
		}

		actor := "unknown"
		if models.CurrentUser != nil {
			actor = models.CurrentUser.Username
		}

		// Минимально, чтобы работало без дополнительных полей в UI:
		// берём "первого" клиента и "первую" услугу поставщика из БД.
		// (Позже можно заменить на Select-ы в форме: клиент/поставщик/услуга.)
		var clientID int
		if err := orderRepo.DB.QueryRow(ctx, `SELECT client_id FROM clients ORDER BY client_id LIMIT 1`).Scan(&clientID); err != nil {
			dialog.ShowInformation("Ошибка", "В таблице clients нет записей. Заполни тестовые данные.", w)
			return
		}

		var providerServiceID int
		if err := orderRepo.DB.QueryRow(ctx, `SELECT provider_service_id FROM provider_services ORDER BY provider_service_id LIMIT 1`).Scan(&providerServiceID); err != nil {
			dialog.ShowInformation("Ошибка", "В таблице provider_services нет записей. Заполни тестовые данные.", w)
			return
		}

		if err := orderRepo.Create(ctx, clientID, providerServiceID, title.Text, desc.Text); err != nil {
			dialog.ShowInformation("Ошибка", "Не удалось создать заказ: "+err.Error(), w)
			return
		}

		_ = logRepo.Add(
			ctx,
			actor,
			"Создал заказ: "+title.Text+" [начало: "+startDate.Format(dateLayout)+"]",
		)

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
			widget.NewLabelWithStyle(
				"Новый заказ",
				fyne.TextAlignCenter,
				fyne.TextStyle{Bold: true},
			),
			widget.NewForm(
				widget.NewFormItem(
					"Название",
					container.NewGridWrap(fyne.NewSize(300, 40), title),
				),
				widget.NewFormItem(
					"Описание",
					container.NewGridWrap(fyne.NewSize(300, 120), desc),
				),
				widget.NewFormItem(
					"Дата начала",
					widget.NewLabel(startDate.Format(dateLayout)),
				),
			),
			container.NewHBox(cancel, layout.NewSpacer(), save),
		),
	)

	pop = widget.NewModalPopUp(content, c)
	pop.Show()
}

// ================= EDIT ORDER (ADMIN) =================
func editOrderModal(
	w fyne.Window,
	order *db.OrderView,
	refresh func(),
	orderRepo *db.OrderRepo,
	logRepo *db.LogRepo,
) {
	ctx := context.Background()

	c := w.Canvas()
	block := canvas.NewRectangle(color.NRGBA{0, 0, 0, 120})
	block.Resize(c.Size())
	c.Overlays().Add(block)

	desc := widget.NewMultiLineEntry()
	desc.SetText(order.Description)

	endEntry := widget.NewEntry()
	if order.EndDate != nil && !order.EndDate.IsZero() {
		endEntry.SetText(order.EndDate.Format(dateLayout))
	}
	endEntry.SetPlaceHolder("YYYY-MM-DD")

	status := widget.NewSelect(
		[]string{
			string(models.StatusNew),
			string(models.StatusInWork),
			string(models.StatusDone),
			string(models.StatusCancelled),
		},
		func(string) {},
	)
	status.SetSelected(order.Status)

	var pop *widget.PopUp

	save := widget.NewButton("Сохранить", func() {
		var endDate *time.Time
		if endEntry.Text != "" {
			d, err := time.Parse(dateLayout, endEntry.Text)
			if err != nil || d.Before(order.StartDate) {
				return
			}
			endDate = &d
		}

		actor := "unknown"
		if models.CurrentUser != nil {
			actor = models.CurrentUser.Username
		}

		if err := orderRepo.Update(ctx, order.OrderID, desc.Text, status.Selected, endDate); err != nil {
			dialog.ShowInformation("Ошибка", "Не удалось сохранить: "+err.Error(), w)
			return
		}

		_ = logRepo.Add(
			ctx,
			actor,
			"Отредактировал заказ: "+order.Title+
				" [конец: "+func() string {
				if endDate == nil || endDate.IsZero() {
					return "не задан"
				}
				return endDate.Format(dateLayout)
			}()+"] статус: "+status.Selected,
		)

		refresh()
		pop.Hide()
		c.Overlays().Remove(block)
	})

	content := container.NewPadded(
		container.NewVBox(
			widget.NewLabelWithStyle(
				"Редактирование заказа",
				fyne.TextAlignCenter,
				fyne.TextStyle{Bold: true},
			),
			widget.NewForm(
				widget.NewFormItem(
					"Описание",
					container.NewGridWrap(fyne.NewSize(300, 120), desc),
				),
				widget.NewFormItem(
					"Дата начала",
					widget.NewLabel(order.StartDate.Format(dateLayout)),
				),
				widget.NewFormItem(
					"Дата окончания",
					container.NewGridWrap(fyne.NewSize(300, 40), endEntry),
				),
				widget.NewFormItem("Статус", status),
			),
			save,
		),
	)

	pop = widget.NewModalPopUp(content, c)
	pop.Show()
}
