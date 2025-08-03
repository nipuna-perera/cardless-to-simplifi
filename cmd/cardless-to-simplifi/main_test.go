package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateAndMapHeaders(t *testing.T) {
	tests := []struct {
		name    string
		header  []string
		wantErr bool
	}{
		{
			name:    "valid header",
			header:  []string{"settled date", "type", "status", "payee", "amount", "category"},
			wantErr: false,
		},
		{
			name:    "valid header with different casing",
			header:  []string{"Settled Date", "Type", "Status", "Payee", "Amount", "Category"},
			wantErr: false,
		},
		{
			name:    "missing settled date",
			header:  []string{"type", "status", "payee", "amount", "category"},
			wantErr: true,
		},
		{
			name:    "missing payee",
			header:  []string{"settled date", "type", "status", "amount", "category"},
			wantErr: true,
		},
		{
			name:    "missing amount",
			header:  []string{"settled date", "type", "status", "payee", "category"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validateAndMapHeaders(tt.header)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateAndMapHeaders() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConvertRecord(t *testing.T) {
	columnMap := map[string]int{
		"settled date": 0,
		"type":         1,
		"status":       2,
		"payee":        3,
		"amount":       4,
		"category":     5,
	}

	tests := []struct {
		name    string
		record  []string
		want    *OutputRecord
		wantErr bool
	}{
		{
			name:   "valid record with positive amount",
			record: []string{"2024-01-16", "Purchase", "Settled", "Starbucks", "5.25", "Food & Dining"},
			want: &OutputRecord{
				Date:   "2024-01-16",
				Payee:  "Starbucks",
				Amount: "-5.25",
				Tags:   "",
			},
			wantErr: false,
		},
		{
			name:   "valid record with negative amount",
			record: []string{"2024-01-16", "Payment", "Settled", "Payment", "-1,374.81", ""},
			want: &OutputRecord{
				Date:   "2024-01-16",
				Payee:  "Payment",
				Amount: "1374.81",
				Tags:   "",
			},
			wantErr: false,
		},
		{
			name:    "empty settled date",
			record:  []string{"", "Purchase", "Settled", "Starbucks", "5.25", "Food & Dining"},
			want:    nil,
			wantErr: true,
		},
		{
			name:    "empty payee",
			record:  []string{"2024-01-16", "Purchase", "Settled", "", "5.25", "Food & Dining"},
			want:    nil,
			wantErr: true,
		},
		{
			name:    "empty amount",
			record:  []string{"2024-01-16", "Purchase", "Settled", "Starbucks", "", "Food & Dining"},
			want:    nil,
			wantErr: true,
		},
		{
			name:    "record too short",
			record:  []string{"2024-01-16", "Purchase", "Settled"},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := convertRecord(tt.record, columnMap)
			if (err != nil) != tt.wantErr {
				t.Errorf("convertRecord() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != nil && tt.want != nil {
				if got.Date != tt.want.Date || got.Payee != tt.want.Payee || got.Amount != tt.want.Amount || got.Tags != tt.want.Tags {
					t.Errorf("convertRecord() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestFlipAmountSign(t *testing.T) {
	tests := []struct {
		name   string
		amount string
		want   string
	}{
		{"positive amount", "10.91", "-10.91"},
		{"negative amount", "-1,374.81", "1374.81"},
		{"amount with commas", "4,046.63", "-4046.63"},
		{"negative with commas", "-1,000.00", "1000.00"},
		{"zero amount", "0.00", "-0.00"},
		{"decimal amount", "1.50", "-1.50"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := flipAmountSign(tt.amount)
			if err != nil {
				t.Errorf("flipAmountSign() error = %v", err)
				return
			}
			if got != tt.want {
				t.Errorf("flipAmountSign() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestProcessCSV(t *testing.T) {
	// Create a temporary directory for test files
	tempDir := t.TempDir()

	// Create test input file
	inputFile := filepath.Join(tempDir, "test_input.csv")
	inputContent := `settled date,type,status,payee,amount,category
2024-01-16,Purchase,Settled,Starbucks,5.25,Food & Dining
2024-01-15,Payment,Settled,Shell Gas Station,-45.00,Gas & Fuel`

	if err := os.WriteFile(inputFile, []byte(inputContent), 0644); err != nil {
		t.Fatalf("Failed to create test input file: %v", err)
	}

	// Create output file path
	outputFile := filepath.Join(tempDir, "test_output.csv")

	// Process the CSV
	err := processCSV(inputFile, outputFile)
	if err != nil {
		t.Fatalf("processCSV() failed: %v", err)
	}

	// Read and validate output file
	outputContent, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	expectedLines := []string{
		"Date,Payee,Amount,Tags",
		"2024-01-16,Starbucks,-5.25,",
		"2024-01-15,Shell Gas Station,45.00,",
	}

	outputLines := strings.Split(strings.TrimSpace(string(outputContent)), "\n")

	if len(outputLines) != len(expectedLines) {
		t.Errorf("Expected %d lines, got %d", len(expectedLines), len(outputLines))
	}

	for i, expectedLine := range expectedLines {
		if i >= len(outputLines) {
			t.Errorf("Missing line %d: expected '%s'", i+1, expectedLine)
			continue
		}
		if outputLines[i] != expectedLine {
			t.Errorf("Line %d: expected '%s', got '%s'", i+1, expectedLine, outputLines[i])
		}
	}
}
