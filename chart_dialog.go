package main

import (
	"fmt"

	"datamanager/internal/database"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func showChartDialog(w fyne.Window) {
	stats, err := database.GetGenreStats()

	if err != nil {
		dialog.ShowError(err, w)
		return
	}

	if len(stats) == 0 {
		dialog.ShowInformation(
			"Статистика",
			"Нет данных для построения графика",
			w,
		)
		return
	}

	total := 0
	maxCount := 0

	for _, stat := range stats {
		total += stat.Count

		if stat.Count > maxCount {
			maxCount = stat.Count
		}
	}

	title := widget.NewLabelWithStyle(
		"Распределение книг по жанрам",
		fyne.TextAlignCenter,
		fyne.TextStyle{Bold: true},
	)

	content := container.NewVBox(
		title,
		widget.NewLabel(
			fmt.Sprintf("Всего книг: %d", total),
		),
		widget.NewSeparator(),
	)

	for _, stat := range stats {
		count := stat.Count
		percent := float64(count) /
			float64(total) * 100

		label := widget.NewLabel(
			fmt.Sprintf(
				"%s — %d книг (%.1f%%)",
				stat.Genre,
				count,
				percent,
			),
		)

		bar := widget.NewProgressBar()
		bar.Min = 0
		bar.Max = float64(maxCount)

		bar.TextFormatter = func() string {
			return fmt.Sprintf("%d", count)
		}

		bar.SetValue(float64(count))

		content.Add(label)
		content.Add(bar)
		content.Add(widget.NewSeparator())
	}

	scroll := container.NewVScroll(content)
	scroll.SetMinSize(fyne.NewSize(550, 350))

	d := dialog.NewCustom(
		"Статистика каталога",
		"Закрыть",
		scroll,
		w,
	)

	d.Resize(fyne.NewSize(650, 530))
	d.Show()
}
