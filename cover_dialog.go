package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"

	"datamanager/internal/database"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

func showCoverDialog(w fyne.Window, book database.Book) {
	data, err := database.GetCover(book.ID)

	if err != nil {
		dialog.ShowError(err, w)
		return
	}

	cover := canvas.NewImageFromImage(nil)
	cover.FillMode = canvas.ImageFillContain
	cover.SetMinSize(fyne.NewSize(230, 240))

	status := widget.NewLabel("Обложка отсутствует")

	updateImage := func(data []byte) {
		if len(data) == 0 {
			cover.Image = nil
			cover.Refresh()
			status.SetText("Обложка отсутствует")
			return
		}

		img, _, err := image.Decode(
			bytes.NewReader(data),
		)

		if err != nil {
			dialog.ShowError(err, w)
			return
		}

		cover.Image = img
		cover.Refresh()

		status.SetText("Обложка сохранена в PostgreSQL")
	}

	updateImage(data)

	choose := widget.NewButton(
		"Выбрать изображение",
		func() {
			d := dialog.NewFileOpen(
				func(file fyne.URIReadCloser, err error) {
					if err != nil {
						dialog.ShowError(err, w)
						return
					}

					if file == nil {
						return
					}

					defer file.Close()

					const maxSize = 10 * 1024 * 1024

					content, err := io.ReadAll(
						io.LimitReader(file, maxSize+1),
					)

					if err != nil {
						dialog.ShowError(err, w)
						return
					}

					if len(content) > maxSize {
						dialog.ShowError(
							fmt.Errorf("максимальный размер — 10 МБ"),
							w,
						)
						return
					}

					config, _, err := image.DecodeConfig(
						bytes.NewReader(content),
					)

					if err != nil {
						dialog.ShowError(err, w)
						return
					}

					if config.Width > 5000 ||
						config.Height > 5000 {
						dialog.ShowError(
							fmt.Errorf("слишком большое разрешение"),
							w,
						)
						return
					}

					_, _, err = image.Decode(
						bytes.NewReader(content),
					)

					if err != nil {
						dialog.ShowError(err, w)
						return
					}

					err = database.SaveCover(
						book.ID, content,
					)

					if err != nil {
						dialog.ShowError(err, w)
						return
					}

					updateImage(content)
				},
				w,
			)

			d.SetFilter(
				storage.NewExtensionFileFilter(
					[]string{".jpg", ".jpeg", ".png"},
				),
			)

			d.Resize(fyne.NewSize(750, 500))
			d.Show()
		},
	)

	remove := widget.NewButton(
		"Удалить обложку",
		func() {
			err := database.DeleteCover(book.ID)

			if err != nil {
				dialog.ShowError(err, w)
				return
			}

			updateImage(nil)
		},
	)

	title := widget.NewLabelWithStyle(
		book.Name,
		fyne.TextAlignCenter,
		fyne.TextStyle{Bold: true},
	)

	content := container.NewVBox(
		title,
		widget.NewLabel("Жанр: "+book.Cat),
		cover,
		status,
		choose,
		remove,
	)

	d := dialog.NewCustom(
		"Обложка книги",
		"Закрыть",
		content,
		w,
	)

	d.Resize(fyne.NewSize(440, 580))
	d.Show()
}
