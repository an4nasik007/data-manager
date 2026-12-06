package export

import (
	"fmt"
	"io"
	"time"

	"datamanager/internal/database"

	"github.com/go-pdf/fpdf"
	"golang.org/x/image/font/gofont/goregular"
)

func ExportPDF(out io.Writer, books []database.Book) error {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 15)

	pdf.AddUTF8FontFromBytes(
		"GoRegular", "", goregular.TTF,
	)

	pdf.AddPage()
	pdf.SetFont("GoRegular", "", 18)

	pdf.CellFormat(
		180, 12, "Каталог книг",
		"", 1, "C", false, 0, "",
	)

	pdf.SetFont("GoRegular", "", 10)

	pdf.CellFormat(
		180, 8,
		"Дата формирования: "+time.Now().Format("02.01.2006"),
		"", 1, "L", false, 0, "",
	)

	pdf.CellFormat(
		180, 8,
		fmt.Sprintf("Количество записей: %d", len(books)),
		"", 1, "L", false, 0, "",
	)

	pdf.Ln(4)

	pdf.SetFillColor(220, 230, 245)
	pdf.SetDrawColor(160, 160, 160)
	pdf.SetFont("GoRegular", "", 11)

	drawHeader := func() {
		pdf.CellFormat(15, 10, "ID", "1", 0, "C", true, 0, "")
		pdf.CellFormat(105, 10, "Название книги", "1", 0, "C", true, 0, "")
		pdf.CellFormat(60, 10, "Жанр", "1", 1, "C", true, 0, "")
	}

	drawHeader()

	for _, book := range books {
		values := []string{
			fmt.Sprint(book.ID),
			book.Name,
			book.Cat,
		}

		widths := []float64{15, 105, 60}

		height := 9.0

		for i, value := range values {
			lines := pdf.SplitText(value, widths[i]-4)
			h := float64(len(lines))*6 + 3

			if h > height {
				height = h
			}
		}

		if pdf.GetY()+height > 282 {
			pdf.AddPage()
			drawHeader()
		}

		x, y := pdf.GetXY()

		for i, value := range values {
			pdf.Rect(x, y, widths[i], height, "D")

			pdf.SetXY(x+2, y+1.5)

			pdf.MultiCell(
				widths[i]-4, 6, value,
				"", "L", false,
			)

			x += widths[i]
		}

		pdf.SetXY(15, y+height)
	}

	return pdf.Output(out)
}
