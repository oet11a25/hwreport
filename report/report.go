package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"hwreport/collector"
	"hwreport/rating"
)

type HardwareReport struct {
	Collector collector.HardwareInfo `json:"collector"`
	Rating     rating.Score          `json:"rating"`
	Filename   string                `json:"-"`
}

func New(hwInfo *collector.HardwareInfo) *HardwareReport {
	hwScore := rating.Calculate(hwInfo)
	return &HardwareReport{
		Collector: *hwInfo,
		Rating:    *hwScore,
	}
}

func Save(r *HardwareReport, filename string) error {
	if filename == "" {
		hostname := r.Collector.Hostname
		if hostname == "" {
			hostname = "unknown"
		}
		timestamp := time.Now().Format("2006-01-02_15-04-05")
		filename = fmt.Sprintf("hwreport_%s_%s.json", hostname, timestamp)
	}

	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal report: %w", err)
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write report: %w", err)
	}

	r.Filename = filename
	return nil
}

func Load(filename string) (*HardwareReport, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var r HardwareReport
	err = json.Unmarshal(data, &r)
	if err != nil {
		return nil, fmt.Errorf("failed to parse report: %w", err)
	}

	r.Filename = filename
	return &r, nil
}

func List(dir string) ([]string, error) {
	if dir == "" {
		dir = "."
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var reports []string
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			if len(entry.Name()) > 9 && entry.Name()[:9] == "hwreport" {
				reports = append(reports, entry.Name())
			}
		}
	}

	return reports, nil
}