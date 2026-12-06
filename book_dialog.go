package main

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"datamanager/internal/database"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func showBookDialog(
	w fyne.Window,
	book *database.Book,
	onSaved func(),
) {
	name := widget.NewEntry()
	name.SetPlaceHolder("Название книги")

	category := widget.NewEntry()
	category.SetPlaceHolder("Жанр книги")

	title := "Добавление книги"
	buttonText := "Добавить"

	if book != nil {
		title = "Изменение книги"
		buttonText = "Сохранить"

		name.SetText(book.Name)
		category.SetText(book.Cat)
	}

	form := []*widget.FormItem{
		widget.NewFormItem("Название", name),
		widget.NewFormItem("Жанр", category),
	}

	d := dialog.NewForm(
		title,
		buttonText,
		"Отмена",
		form,
		func(ok bool) {
			if !ok {
				return
			}

			bookName := strings.TrimSpace(name.Text)
			bookCat := strings.TrimSpace(category.Text)

			if bookName == "" || bookCat == "" {
				dialog.ShowError(
					fmt.Errorf("заполните все поля"),
					w,
				)
				return
			}

			if utf8.RuneCountInString(bookName) > 200 ||
				utf8.RuneCountInString(bookCat) > 100 {
				dialog.ShowError(
					fmt.Errorf("превышена длина поля"),
					w,
				)
				return
			}

			var err error

			if book == nil {
				err = database.AddBook(
					bookName, bookCat,
				)
			} else {
				err = database.UpdateBook(
					book.ID, bookName, bookCat,
				)
			}

			if err != nil {
				dialog.ShowError(err, w)
				return
			}

			onSaved()

			dialog.ShowInformation(
				"Успешно",
				"Запись сохранена",
				w,
			)
		},
		w,
	)

	d.Resize(fyne.NewSize(480, 250))
	d.Show()
}
