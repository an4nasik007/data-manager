package main

import (
	"fmt"
	"io"

	"datamanager/internal/database"
	"datamanager/internal/export"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
)

func showExportDialog(
	w fyne.Window,
	books []database.Book,
	format string,
) {
	if len(books) == 0 {
		dialog.ShowInformation(
			"Экспорт",
			"Нет записей для экспорта",
			w,
		)
		return
	}

	records := append([]database.Book(nil), books...)

	var exportFunc func(io.Writer, []database.Book) error

	switch format {
	case "pdf":
		exportFunc = export.ExportPDF
	case "docx":
		exportFunc = export.ExportWord
	default:
		return
	}

	d := dialog.NewFileSave(
		func(file fyne.URIWriteCloser, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}

			if file == nil {
				return
			}

			path := file.URI().Path()

			err = exportFunc(file, records)
			closeErr := file.Close()

			if err != nil {
				dialog.ShowError(err, w)
				return
			}

			if closeErr != nil {
				dialog.ShowError(closeErr, w)
				return
			}

			dialog.ShowInformation(
				"Экспорт завершён",
				fmt.Sprintf(
					"Документ успешно сохранён:\n%s\n\nЗаписей: %d",
					path, len(records),
				),
				w,
			)
		},
		w,
	)

	d.SetFileName("books_report." + format)

	d.SetFilter(
		storage.NewExtensionFileFilter(
			[]string{"." + format},
		),
	)

	d.Resize(fyne.NewSize(750, 500))
	d.Show()
}
