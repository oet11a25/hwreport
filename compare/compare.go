package compare

import (
	"fmt"

	"hwreport/report"
)

type Comparison struct {
	Reports   []*report.HardwareReport `json:"reports"`
	Field     string                  `json:"field"`
	Results   []FieldComparison      `json:"results"`
}

type FieldComparison struct {
	Field    string   `json:"field"`
	Name    string   `json:"name"`
	Values  []string `json:"values"`
	Best    int      `json:"best"`
}

func Compare(filenames []string) (*Comparison, error) {
	if len(filenames) < 2 {
		return nil, fmt.Errorf("need at least 2 reports to compare")
	}

	reports := make([]*report.HardwareReport, 0, len(filenames))

	for _, f := range filenames {
		r, err := report.Load(f)
		if err != nil {
			return nil, fmt.Errorf("failed to load %s: %w", f, err)
		}
		reports = append(reports, r)
	}

	comp := &Comparison{
		Reports: reports,
	}

	comp.Results = []FieldComparison{
		comp.compareCPU(),
		comp.compareRAM(),
		comp.compareDisk(),
		comp.compareGPU(),
		comp.compareRating(),
	}

	return comp, nil
}

func (c *Comparison) compareCPU() FieldComparison {
	values := make([]string, len(c.Reports))
	best := 0
	bestVal := 0

	for i, r := range c.Reports {
		values[i] = fmt.Sprintf("%s (%d cores, %d threads)", 
			r.Collector.CPU.Model, 
			r.Collector.CPU.Cores, 
			r.Collector.CPU.Threads)
		if r.Collector.CPU.Cores > bestVal {
			bestVal = r.Collector.CPU.Cores
			best = i
		}
	}

	return FieldComparison{
		Field: "cpu",
		Name:  "CPU",
		Values: values,
		Best:  best,
	}
}

func (c *Comparison) compareRAM() FieldComparison {
	values := make([]string, len(c.Reports))
	best := 0
	bestVal := float64(0)

	for i, r := range c.Reports {
		values[i] = fmt.Sprintf("%.1f GB", r.Collector.Memory.TotalGB)
		if r.Collector.Memory.TotalGB > bestVal {
			bestVal = r.Collector.Memory.TotalGB
			best = i
		}
	}

	return FieldComparison{
		Field: "ram",
		Name:  "RAM",
		Values: values,
		Best:  best,
	}
}

func (c *Comparison) compareDisk() FieldComparison {
	values := make([]string, len(c.Reports))
	best := 0
	bestVal := float64(0)

	for i, r := range c.Reports {
		var totalGB float64
		var diskTypes []string
		for _, d := range r.Collector.Disks {
			totalGB += d.SizeGB
			diskTypes = append(diskTypes, d.Type)
		}
		values[i] = fmt.Sprintf("%.0f GB (%s)", totalGB, join(diskTypes, ","))
		if totalGB > bestVal {
			bestVal = totalGB
			best = i
		}
	}

	return FieldComparison{
		Field: "disk",
		Name:  "Disk",
		Values: values,
		Best:  best,
	}
}

func (c *Comparison) compareGPU() FieldComparison {
	values := make([]string, len(c.Reports))
	best := 0
	bestVal := float64(0)

	for i, r := range c.Reports {
		if len(r.Collector.GPU.GraphicsCards) == 0 {
			values[i] = "None"
			continue
		}
		var maxVRAM float64
		var models []string
		for _, g := range r.Collector.GPU.GraphicsCards {
			if g.VRAMGB > maxVRAM {
				maxVRAM = g.VRAMGB
			}
			models = append(models, g.Model)
		}
		values[i] = fmt.Sprintf("%s (%.0f VRAM)", join(models, ","), maxVRAM)
		if maxVRAM > bestVal {
			bestVal = maxVRAM
			best = i
		}
	}

	return FieldComparison{
		Field: "gpu",
		Name:  "GPU",
		Values: values,
		Best:  best,
	}
}

func (c *Comparison) compareRating() FieldComparison {
	values := make([]string, len(c.Reports))
	best := 0
	bestVal := 0

	for i, r := range c.Reports {
		values[i] = fmt.Sprintf("%d/100", r.Rating.Total)
		if r.Rating.Total > bestVal {
			bestVal = r.Rating.Total
			best = i
		}
	}

	return FieldComparison{
		Field: "rating",
		Name:  "Overall Rating",
		Values: values,
		Best:  best,
	}
}

func join(arr []string, sep string) string {
	if len(arr) == 0 {
		return ""
	}
	result := arr[0]
	for i := 1; i < len(arr); i++ {
		result += sep + arr[i]
	}
	return result
}

func GenerateTable(comp *Comparison) string {
	output := ""
	output += "\n============================================================\n"
	output += "           HARDWARE REPORT COMPARISON\n"
	output += "============================================================\n\n"

	basename := make([]string, len(comp.Reports))
	for i, r := range comp.Reports {
		basename[i] = r.Filename
		if basename[i] == "" {
			basename[i] = fmt.Sprintf("Report-%d", i+1)
		}
	}

	maxFieldLen := 15
	maxValLen := 40
	for _, f := range comp.Results {
		if len(f.Name) > maxFieldLen {
			maxFieldLen = len(f.Name)
		}
		for _, v := range f.Values {
			if len(v) > maxValLen {
				maxValLen = len(v)
			}
		}
	}
	if maxValLen > 50 {
		maxValLen = 50
	}

	output += fmt.Sprintf("%-*s ", maxFieldLen+2, "")
	for _, b := range basename {
		if len(b) > 20 {
			b = b[:17] + "..."
		}
		output += fmt.Sprintf("| %-20s ", b[:min(len(b), 20)])
	}
	output += "\n"
	output += fmt.Sprintf("%s", repeatStr("=", maxFieldLen+2))
	for range basename {
		output += fmt.Sprintf("+%-21s", repeatStr("=", 21))
	}
	output += "\n"

	for _, f := range comp.Results {
		name := f.Name + ":"
		output += fmt.Sprintf("%-*s ", maxFieldLen+2, name)
		for i, v := range f.Values {
			truncV := v
			if len(truncV) > 20 {
				truncV = truncV[:17] + "..."
			}
			if i == f.Best {
				output += fmt.Sprintf("| \033[32m%-20s\033[0m ", truncV)
			} else {
				output += fmt.Sprintf("| %-20s ", truncV)
			}
		}
		output += "\n"
	}

	output += "\n\033[32mGreen\033[0m = Best in category\n"

	return output
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func repeatStr(s string, count int) string {
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}