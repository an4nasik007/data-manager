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

	status := widget.NewLabel("Нет подключения к базе данных")

	var books []database.Book
	var filteredBooks []database.Book
	var selectedBook *database.Book

	// Таблица
	table := widget.NewTable(
		func() (int, int) {
			return len(filteredBooks) + 1, 3
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			label := obj.(*widget.Label)

			if id.Row == 0 {
				headers := []string{
					"ID", "Название книги", "Жанр",
				}
				label.TextStyle = fyne.TextStyle{Bold: true}
				label.SetText(headers[id.Col])
				return
			}

			label.TextStyle = fyne.TextStyle{}

			if id.Row > len(filteredBooks) {
				label.SetText("")
				return
			}

			book := filteredBooks[id.Row-1]

			switch id.Col {
			case 0:
				label.SetText(strconv.Itoa(book.ID))
			case 1:
				label.SetText(book.Name)
			case 2:
				label.SetText(book.Cat)
			}
		},
	)

	table.SetColumnWidth(0, 60)
	table.SetColumnWidth(1, 470)
	table.SetColumnWidth(2, 220)

	// Кнопки
	connect := widget.NewButton("Подключиться", nil)
	disconnect := widget.NewButton("Отключиться", nil)
	refresh := widget.NewButton("Обновить", nil)
	add := widget.NewButton("Добавить", nil)
	edit := widget.NewButton("Изменить", nil)
	remove := widget.NewButton("Удалить", nil)
	exportPDF := widget.NewButton("Экспорт PDF", nil)
	exportWord := widget.NewButton("Экспорт Word", nil)
	chart := widget.NewButton("График", nil)
	cover := widget.NewButton("Обложка книги", nil)

	filter := widget.NewEntry()
	filter.SetPlaceHolder("Введите жанр книги")

	counter := widget.NewLabel("Записей: 0")

	// Очистка выбора
	clearSelection := func() {
		selectedBook = nil
		edit.Disable()
		remove.Disable()
		cover.Disable()
	}

	// Выбор записи
	table.OnSelected = func(id widget.TableCellID) {
		if !database.IsConnected() ||
			id.Row == 0 ||
			id.Row > len(filteredBooks) {
			clearSelection()
			return
		}

		book := filteredBooks[id.Row-1]
		selectedBook = &book

		edit.Enable()
		remove.Enable()
		cover.Enable()
	}

	table.OnUnselected = func(id widget.TableCellID) {
		clearSelection()
	}

	// Доступность экспорта
	updateExportButtons := func() {
		if database.IsConnected() &&
			len(filteredBooks) > 0 {
			exportPDF.Enable()
			exportWord.Enable()
		} else {
			exportPDF.Disable()
			exportWord.Disable()
		}
	}

	// Фильтрация
	applyFilter := func() {
		value := strings.ToLower(
			strings.TrimSpace(filter.Text),
		)

		filteredBooks = nil

		for _, book := range books {
			category := strings.ToLower(book.Cat)

			if value == "" ||
				strings.Contains(category, value) {
				filteredBooks = append(filteredBooks, book)
			}
		}

		table.UnselectAll()
		clearSelection()
		table.Refresh()

		counter.SetText(fmt.Sprintf(
			"Записей: %d из %d",
			len(filteredBooks),
			len(books),
		))

		updateExportButtons()
	}

	filter.OnChanged = func(value string) {
		applyFilter()
	}

	// Загрузка данных
	loadBooks := func() {
		result, err := database.GetBooks()

		if err != nil {
			dialog.ShowError(err, w)
			return
		}

		books = result
		applyFilter()
	}

	refresh.OnTapped = func() {
		loadBooks()
	}

	// Состояние подключения
	setConnected := func(connected bool) {
		if connected {
			connect.Disable()
			disconnect.Enable()
			refresh.Enable()
			filter.Enable()
			add.Enable()
			chart.Enable()
		} else {
			connect.Enable()
			disconnect.Disable()
			refresh.Disable()
			filter.Disable()
			add.Disable()
			chart.Disable()
		}

		clearSelection()
		updateExportButtons()
	}

	// Подключение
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

	// Отключение
	disconnect.OnTapped = func() {
		database.Disconnect()

		books = nil
		filteredBooks = nil

		filter.SetText("")
		applyFilter()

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

	// Добавление
	add.OnTapped = func() {
		if !database.IsConnected() {
			return
		}

		showBookDialog(w, nil, func() {
			filter.SetText("")
			loadBooks()
			table.ScrollToBottom()
		})
	}

	// Изменение
	edit.OnTapped = func() {
		if selectedBook == nil {
			return
		}

		book := *selectedBook

		showBookDialog(w, &book, func() {
			filter.SetText("")
			loadBooks()
		})
	}

	// Удаление
	remove.OnTapped = func() {
		if selectedBook == nil {
			return
		}

		book := *selectedBook

		dialog.ShowConfirm(
			"Удаление книги",
			fmt.Sprintf(
				"Удалить книгу «%s»?",
				book.Name,
			),
			func(ok bool) {
				if !ok {
					return
				}

				err := database.DeleteBook(book.ID)

				if err != nil {
					dialog.ShowError(err, w)
					return
				}

				loadBooks()

				dialog.ShowInformation(
					"Удаление",
					"Книга успешно удалена",
					w,
				)
			},
			w,
		)
	}

	// Экспорт документов
	exportPDF.OnTapped = func() {
		showExportDialog(
			w, filteredBooks, "pdf",
		)
	}

	exportWord.OnTapped = func() {
		showExportDialog(
			w, filteredBooks, "docx",
		)
	}

	// Построение графика
	chart.OnTapped = func() {
		showChartDialog(w)
	}

	// Управление обложкой
	cover.OnTapped = func() {
		if selectedBook == nil {
			return
		}

		showCoverDialog(w, *selectedBook)
	}

	setConnected(false)

	// Верхняя панель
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

	// Нижняя панель
	bottom := container.NewVBox(
		container.NewGridWithColumns(
			4, add, edit, remove, refresh,
		),
		container.NewGridWithColumns(
			4, exportWord, exportPDF, cover, chart,
		),
		widget.NewSeparator(),
		container.NewBorder(
			nil, nil, status, counter,
		),
	)

	// Главное окно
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
