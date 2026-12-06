package main

import (
	"datamanager/internal/database"
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("DataManager — Каталог книг")
	w.Resize(fyne.NewSize(900, 600))

	status := widget.NewLabel(
		"Нет подключения к базе данных",
	)

	table := widget.NewTable(
		func() (int, int) {
			return 1, 3
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			headers := []string{
				"ID", "Название книги", "Жанр",
			}
			obj.(*widget.Label).SetText(headers[id.Col])
		},
	)

	table.SetColumnWidth(0, 60)
	table.SetColumnWidth(1, 470)
	table.SetColumnWidth(2, 220)

	connect := widget.NewButton("Подключиться", nil)
	disconnect := widget.NewButton("Отключиться", nil)
	refresh := widget.NewButton("Обновить", nil)
	add := widget.NewButton("Добавить", nil)
	edit := widget.NewButton("Изменить", nil)
	remove := widget.NewButton("Удалить", nil)
	exportPDF := widget.NewButton("Экспорт PDF", nil)
	chart := widget.NewButton("График", nil)

	filter := widget.NewEntry()
	filter.SetPlaceHolder("Введите жанр книги")

	setConnected := func(connected bool) {
		if connected {
			connect.Disable()
			disconnect.Enable()
		} else {
			connect.Enable()
			disconnect.Disable()
		}

		// Остальные функции добавим позднее.
		for _, button := range []*widget.Button{
			refresh, add, edit, remove,
			exportPDF, chart,
		} {
			button.Disable()
		}
		filter.Disable()
	}

	connect.OnTapped = func() {
		host := widget.NewEntry()
		host.SetText("localhost")

		port := widget.NewEntry()
		port.SetText("5432")

		dbName := widget.NewEntry()
		dbName.SetText("ud")

		user := widget.NewEntry()
		user.SetText("ud_user")

		password := widget.NewPasswordEntry()
		password.SetPlaceHolder("Введите пароль")

		form := []*widget.FormItem{
			widget.NewFormItem("Адрес сервера", host),
			widget.NewFormItem("Порт", port),
			widget.NewFormItem("Имя базы данных", dbName),
			widget.NewFormItem("Логин", user),
			widget.NewFormItem("Пароль", password),
		}

		d := dialog.NewForm(
			"Подключение к базе данных",
			"Подключиться",
			"Отмена",
			form,
			func(ok bool) {
				if !ok {
					return
				}

				if strings.TrimSpace(host.Text) == "" ||
					strings.TrimSpace(dbName.Text) == "" ||
					strings.TrimSpace(user.Text) == "" ||
					password.Text == "" {
					dialog.ShowError(
						fmt.Errorf("заполните все поля"),
						w,
					)
					return
				}

				portNumber, err := strconv.Atoi(port.Text)
				if err != nil ||
					portNumber < 1 ||
					portNumber > 65535 {
					dialog.ShowError(
						fmt.Errorf("некорректный порт"),
						w,
					)
					return
				}

				cfg := database.Config{
					Host:     strings.TrimSpace(host.Text),
					Port:     port.Text,
					Database: strings.TrimSpace(dbName.Text),
					User:     strings.TrimSpace(user.Text),
					Password: password.Text,
				}

				err = database.Connect(cfg)
				if err != nil {
					dialog.ShowError(err, w)
					return
				}

				setConnected(true)

				status.SetText(
					"Подключено к PostgreSQL — " +
						cfg.Database,
				)

				dialog.ShowInformation(
					"Подключение",
					"Соединение успешно установлено",
					w,
				)
			},
			w,
		)

		d.Resize(fyne.NewSize(480, 340))
		d.Show()
	}

	disconnect.OnTapped = func() {
		database.Disconnect()
		setConnected(false)

		status.SetText(
			"Нет подключения к базе данных",
		)

		dialog.ShowInformation(
			"Подключение",
			"Соединение разорвано",
			w,
		)
	}

	setConnected(false)

	top := container.NewVBox(
		container.NewHBox(connect, disconnect),
		widget.NewSeparator(),
		widget.NewLabel("Каталог книг"),
		container.NewBorder(
			nil, nil,
			widget.NewLabel("Жанр:"),
			nil, filter,
		),
	)

	bottom := container.NewVBox(
		container.NewGridWithColumns(
			4, add, edit, remove, refresh,
		),
		container.NewGridWithColumns(
			2, exportPDF, chart,
		),
		widget.NewSeparator(),
		status,
	)

	w.SetContent(
		container.NewBorder(
			top, bottom, nil, nil, table,
		),
	)

	w.SetOnClosed(func() {
		database.Disconnect()
	})

	w.CenterOnScreen()
	w.ShowAndRun()
}
