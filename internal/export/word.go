package export

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
	"time"

	"datamanager/internal/database"
)

func escapeXML(value string) string {
	var result strings.Builder
	xml.EscapeText(&result, []byte(value))
	return result.String()
}

func ExportWord(out io.Writer, books []database.Book) error {
	var body strings.Builder

	body.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:body>`)

	body.WriteString(`
<w:p>
<w:pPr><w:jc w:val="center"/></w:pPr>
<w:r>
<w:rPr><w:b/><w:sz w:val="32"/></w:rPr>
<w:t>Каталог книг</w:t>
</w:r>
</w:p>`)

	body.WriteString(fmt.Sprintf(
		`<w:p><w:r><w:t>Дата формирования: %s</w:t></w:r></w:p>`,
		time.Now().Format("02.01.2006"),
	))

	body.WriteString(fmt.Sprintf(
		`<w:p><w:r><w:t>Количество записей: %d</w:t></w:r></w:p>`,
		len(books),
	))

	body.WriteString(`
<w:tbl>
<w:tblPr>
<w:tblW w:w="9000" w:type="dxa"/>
<w:tblBorders>
<w:top w:val="single" w:sz="4"/>
<w:left w:val="single" w:sz="4"/>
<w:bottom w:val="single" w:sz="4"/>
<w:right w:val="single" w:sz="4"/>
<w:insideH w:val="single" w:sz="4"/>
<w:insideV w:val="single" w:sz="4"/>
</w:tblBorders>
</w:tblPr>
<w:tblGrid>
<w:gridCol w:w="800"/>
<w:gridCol w:w="5200"/>
<w:gridCol w:w="3000"/>
</w:tblGrid>`)

	writeRow := func(values []string, header bool) {
		body.WriteString("<w:tr>")

		if header {
			body.WriteString(`<w:trPr><w:tblHeader/></w:trPr>`)
		}

		widths := []int{800, 5200, 3000}

		for i, value := range values {
			body.WriteString(fmt.Sprintf(
				`<w:tc><w:tcPr><w:tcW w:w="%d" w:type="dxa"/>`,
				widths[i],
			))

			if header {
				body.WriteString(`<w:shd w:fill="DCE6F5"/>`)
			}

			body.WriteString("</w:tcPr><w:p><w:r>")

			if header {
				body.WriteString("<w:rPr><w:b/></w:rPr>")
			}

			body.WriteString(
				`<w:t xml:space="preserve">` +
					escapeXML(value) +
					"</w:t>",
			)

			body.WriteString("</w:r></w:p></w:tc>")
		}

		body.WriteString("</w:tr>")
	}

	writeRow(
		[]string{"ID", "Название книги", "Жанр"},
		true,
	)

	for _, book := range books {
		writeRow([]string{
			fmt.Sprint(book.ID),
			book.Name,
			book.Cat,
		}, false)
	}

	body.WriteString(`
</w:tbl>
<w:sectPr>
<w:pgSz w:w="11906" w:h="16838"/>
<w:pgMar w:top="1440" w:right="1440"
w:bottom="1440" w:left="1440"/>
</w:sectPr>
</w:body>
</w:document>`)

	writer := zip.NewWriter(out)

	files := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
</Types>`,

		"_rels/.rels": `<?xml version="1.0" encoding="UTF-8"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`,

		"word/document.xml": body.String(),
	}

	for name, content := range files {
		file, err := writer.Create(name)

		if err != nil {
			writer.Close()
			return err
		}

		if _, err := io.WriteString(file, content); err != nil {
			writer.Close()
			return err
		}
	}

	return writer.Close()
}
