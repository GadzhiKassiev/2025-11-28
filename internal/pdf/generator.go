package pdf

import (
	"bytes"
	"fmt"
	"link_checker/internal/storage"

	"github.com/jung-kurt/gofpdf"
)

func GenerateReport(linkSets []storage.LinkSet) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, "Website Availability Report")
	pdf.Ln(15)

	pdf.SetFont("Arial", "", 10)

	for _, linkSet := range linkSets {
		pdf.SetFont("", "B", 12)
		pdf.Cell(0, 8, fmt.Sprintf("Link Set #%d:", linkSet.LinksNum))
		pdf.Ln(8)
		pdf.SetFont("", "", 10)

		for link, status := range linkSet.Links {
			pdf.Cell(0, 6, fmt.Sprintf("  -- %s - %s", link, status))
			pdf.Ln(6)
		}
		pdf.Ln(5)
	}

	var buffer bytes.Buffer
	err := pdf.Output(&buffer)
	return buffer.Bytes(), err
}
