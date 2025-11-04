package utils

import (
    "fmt"
    "os"
    "path/filepath"

    "github.com/jung-kurt/gofpdf"
    "task/internal/models"
)

func GenerateItineraryPDF(it models.Itinerary) (string, error) {
    if err := os.MkdirAll("output", 0755); err != nil {
        return "", err
    }
    fileName := fmt.Sprintf("itinerary_%s.pdf", it.ID)
    outPath := filepath.Join("output", fileName)

    pdf := gofpdf.New("P", "mm", "A4", "")
    pdf.AddPage()
    pdf.SetFont("Arial", "B", 16)
    pdf.Cell(0, 10, it.Title)
    pdf.Ln(12)

    pdf.SetFont("Arial", "", 11)
    pdf.Cell(0, 8, fmt.Sprintf("User ID: %s", it.UserID))
    pdf.Ln(8)
    pdf.Cell(0, 8, fmt.Sprintf("Start: %s   End: %s", it.StartDate.Format("2006-01-02"), it.EndDate.Format("2006-01-02")))
    pdf.Ln(12)

    for _, d := range it.Days {
        pdf.SetFont("Arial", "B", 12)
        pdf.Cell(0, 7, fmt.Sprintf("Day %d - %s", d.DayNumber, d.Date.Format("2006-01-02")))
        pdf.Ln(8)
        for _, a := range d.Activities {
            pdf.SetFont("Arial", "", 11)
            pdf.MultiCell(0, 6, fmt.Sprintf("%s: %s - %s (%s)", a.TimeOfDay, a.Title, a.Desc, a.Location), "", "", false)
            pdf.Ln(2)
        }
        pdf.Ln(4)
    }

    if len(it.Hotels) > 0 {
        pdf.SetFont("Arial", "B", 12)
        pdf.Cell(0, 7, "Hotels")
        pdf.Ln(8)
        for _, h := range it.Hotels {
            pdf.SetFont("Arial", "", 11)
            pdf.Cell(0, 6, fmt.Sprintf("%s, %s (%s to %s) - Nights: %d", h.Name, h.City, h.CheckIn.Format("2006-01-02"), h.CheckOut.Format("2006-01-02"), h.Nights))
            pdf.Ln(6)
        }
        pdf.Ln(6)
    }

    if len(it.Flights) > 0 {
        pdf.SetFont("Arial", "B", 12)
        pdf.Cell(0, 7, "Flights")
        pdf.Ln(8)
        for _, f := range it.Flights {
            pdf.SetFont("Arial", "", 11)
            pdf.Cell(0, 6, fmt.Sprintf("%s %s: %s -> %s (%s to %s)", f.Airline, f.FlightNumber, f.From, f.To, f.Departure.Format("2006-01-02 15:04"), f.Arrival.Format("2006-01-02 15:04")))
            pdf.Ln(6)
        }
        pdf.Ln(6)
    }

    if len(it.Payments) > 0 {
        pdf.SetFont("Arial", "B", 12)
        pdf.Cell(0, 7, "Payment Plan")
        pdf.Ln(8)
        for _, p := range it.Payments {
            pdf.SetFont("Arial", "", 11)
            pdf.Cell(0, 6, fmt.Sprintf("Installment %d: %.2f due %s", p.InstallmentNumber, p.Amount, p.DueDate.Format("2006-01-02")))
            pdf.Ln(6)
        }
        pdf.Ln(6)
    }

    if len(it.Inclusions) > 0 {
        pdf.SetFont("Arial", "B", 12)
        pdf.Cell(0, 7, "Inclusions")
        pdf.Ln(8)
        for _, s := range it.Inclusions {
            pdf.Cell(0, 6, "- "+s)
            pdf.Ln(6)
        }
        pdf.Ln(6)
    }

    if len(it.Exclusions) > 0 {
        pdf.SetFont("Arial", "B", 12)
        pdf.Cell(0, 7, "Exclusions")
        pdf.Ln(8)
        for _, s := range it.Exclusions {
            pdf.Cell(0, 6, "- "+s)
            pdf.Ln(6)
        }
        pdf.Ln(6)
    }

    if err := pdf.OutputFileAndClose(outPath); err != nil {
        return "", err
    }

    return outPath, nil
}