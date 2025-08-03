package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

// InputRecord represents a row from the input CSV
type InputRecord struct {
	TransactionDate string
	SettledDate     string
	Type            string
	Status          string
	Payee           string
	Amount          string
	Category        string
}

// OutputRecord represents a row for the output CSV
type OutputRecord struct {
	Date   string
	Payee  string
	Amount string
	Tags   string
}

func main() {
	// Define command line flags
	inputFile := flag.String("input", "", "Input CSV file path (required)")
	inputFileShort := flag.String("i", "", "Input CSV file path (shorthand)")
	outputFile := flag.String("output", "", "Output CSV file path (required)")
	outputFileShort := flag.String("o", "", "Output CSV file path (shorthand)")
	help := flag.Bool("help", false, "Show help message")

	flag.Parse()

	// Use shorthand flags if provided
	if *inputFileShort != "" {
		*inputFile = *inputFileShort
	}
	if *outputFileShort != "" {
		*outputFile = *outputFileShort
	}

	// Show help if requested or if required parameters are missing
	if *help || *inputFile == "" || *outputFile == "" {
		showHelp()
		return
	}

	// Process the CSV file
	if err := processCSV(*inputFile, *outputFile); err != nil {
		log.Fatalf("Error processing CSV: %v", err)
	}

	fmt.Printf("Successfully processed %s and created %s\n", *inputFile, *outputFile)
}

func showHelp() {
	fmt.Println("CSV Transaction Processor")
	fmt.Println("Converts Cardless CSV format to Simplifi format")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  cardless-to-simplifi -input <input.csv> -output <output.csv>")
	fmt.Println("  cardless-to-simplifi -i <input.csv> -o <output.csv>")
	fmt.Println()
	fmt.Println("Flags:")
	fmt.Println("  -input, -i   string    Input CSV file path (required)")
	fmt.Println("  -output, -o  string    Output CSV file path (required)")
	fmt.Println("  -help                  Show this help message")
	fmt.Println()
	fmt.Println("Input CSV format expected:")
	fmt.Println("  settled date, type, status, payee, amount, category")
	fmt.Println()
	fmt.Println("Output CSV format:")
	fmt.Println("  Date,Payee,Amount,Tags")
}

func processCSV(inputPath, outputPath string) error {
	// Open input file
	inputFile, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer inputFile.Close()

	// Create CSV reader
	reader := csv.NewReader(inputFile)
	reader.TrimLeadingSpace = true

	// Read header row
	header, err := reader.Read()
	if err != nil {
		return fmt.Errorf("failed to read header: %w", err)
	}

	// Validate and map header columns
	columnMap, err := validateAndMapHeaders(header)
	if err != nil {
		return fmt.Errorf("header validation failed: %w", err)
	}

	// Create output file
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outputFile.Close()

	// Create CSV writer
	writer := csv.NewWriter(outputFile)
	defer writer.Flush()

	// Write output header
	if err := writer.Write([]string{"Date", "Payee", "Amount", "Tags"}); err != nil {
		return fmt.Errorf("failed to write output header: %w", err)
	}

	// Process each record
	recordCount := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to read record at line %d: %w", recordCount+2, err)
		}

		// Convert input record to output record
		outputRecord, err := convertRecord(record, columnMap)
		if err != nil {
			return fmt.Errorf("failed to convert record at line %d: %w", recordCount+2, err)
		}

		// Write output record
		if err := writer.Write([]string{outputRecord.Date, outputRecord.Payee, outputRecord.Amount, outputRecord.Tags}); err != nil {
			return fmt.Errorf("failed to write record at line %d: %w", recordCount+2, err)
		}

		recordCount++
	}

	fmt.Printf("Processed %d records\n", recordCount)
	return nil
}

func validateAndMapHeaders(header []string) (map[string]int, error) {
	columnMap := make(map[string]int)
	requiredColumns := []string{"settled date", "payee", "amount"}

	// Normalize header names and create mapping
	for i, col := range header {
		normalized := strings.ToLower(strings.TrimSpace(col))
		columnMap[normalized] = i
	}

	// Check for required columns
	for _, required := range requiredColumns {
		if _, exists := columnMap[required]; !exists {
			return nil, fmt.Errorf("required column '%s' not found in header", required)
		}
	}

	return columnMap, nil
}

func convertRecord(record []string, columnMap map[string]int) (*OutputRecord, error) {
	// Validate record length
	if len(record) < len(columnMap) {
		return nil, fmt.Errorf("record has fewer columns than expected")
	}

	// Extract required fields
	settledDate := strings.TrimSpace(record[columnMap["settled date"]])
	payee := strings.TrimSpace(record[columnMap["payee"]])
	amount := strings.TrimSpace(record[columnMap["amount"]])

	// Validate required fields are not empty
	if settledDate == "" {
		return nil, fmt.Errorf("settled date cannot be empty")
	}
	if payee == "" {
		return nil, fmt.Errorf("payee cannot be empty")
	}
	if amount == "" {
		return nil, fmt.Errorf("amount cannot be empty")
	}

	// Clean up and flip the amount sign
	cleanAmount, err := flipAmountSign(amount)
	if err != nil {
		return nil, fmt.Errorf("failed to process amount '%s': %w", amount, err)
	}

	return &OutputRecord{
		Date:   settledDate,
		Payee:  payee,
		Amount: cleanAmount,
		Tags:   "", // Empty as requested
	}, nil
}

// flipAmountSign cleans up the amount format and flips the sign
// Positive amounts become negative, negative amounts become positive
func flipAmountSign(amount string) (string, error) {
	// Remove commas and extra whitespace
	cleaned := strings.ReplaceAll(strings.TrimSpace(amount), ",", "")

	// Check if amount starts with negative sign
	if strings.HasPrefix(cleaned, "-") {
		// Remove the negative sign to make it positive
		return cleaned[1:], nil
	}

	// Add negative sign to make it negative
	return "-" + cleaned, nil
}
