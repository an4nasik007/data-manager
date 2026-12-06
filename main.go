
package main

import (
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

	table := widget.NewTable(
		func() (int, int) {
			return 1, 3
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			headers := []string{"ID", "Название книги", "Жанр"}
			obj.(*widget.Label).SetText(headers[id.Col])
		},
	)

	table.SetColumnWidth(0, 60)
	table.SetColumnWidth(1, 470)
	table.SetColumnWidth(2, 220)

	connect := widget.NewButton("Подключиться", func() {
		dialog.ShowInformation(
			"Подключение",
			"Форма подключения будет реализована на следующем этапе.",
			w,
		)
	})

	disconnect := widget.NewButton("Отключиться", nil)
	refresh := widget.NewButton("Обновить", nil)
	add := widget.NewButton("Добавить", nil)
	edit := widget.NewButton("Изменить", nil)
	remove := widget.NewButton("Удалить", nil)
	exportPDF := widget.NewButton("Экспорт PDF", nil)
	chart := widget.NewButton("График", nil)

	for _, button := range []*widget.Button{
		disconnect, refresh, add, edit,
		remove, exportPDF, chart,
	} {
		button.Disable()
	}

	filter := widget.NewEntry()
	filter.SetPlaceHolder("Введите жанр книги")
	filter.Disable()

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

	w.CenterOnScreen()
	w.ShowAndRun()
}
