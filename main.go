package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"hwreport/collector"
	"hwreport/compare"
	"hwreport/report"
)

var (
	outputFile string
	listDir    string
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
	colorBold   = "\033[1m"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "hwreport",
		Short: "Hardware Report - Generate, compare, and rate hardware reports",
		Long: `Hardware Report Tool
Create hardware reports, compare multiple systems, and rate hardware performance.
Examples:
  hwreport generate           # Generate report and save to JSON
  hwreport generate -o my.json # Save to specific file
  hwreport compare a.json b.json c.json  # Compare multiple reports
  hwreport list                # List saved reports`,
	}

	generateCmd := &cobra.Command{
		Use:   "generate",
		Short: "Generate hardware report",
		RunE:  runGenerate,
	}
	generateCmd.Flags().StringVarP(&outputFile, "output", "o", "", "Output file (default: hwreport_<hostname>_<timestamp>.json)")

	compareCmd := &cobra.Command{
		Use:   "compare",
		Short: "Compare hardware reports",
		Args:  cobra.MinimumNArgs(2),
		RunE:  runCompare,
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List saved reports",
		RunE:  runList,
	}
	listCmd.Flags().StringVarP(&listDir, "dir", "d", ".", "Directory to list reports from")

	rootCmd.AddCommand(generateCmd, compareCmd, listCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "%sError:%s %v\n", colorRed, colorReset, err)
		os.Exit(1)
	}
}

func runGenerate(cmd *cobra.Command, args []string) error {
	fmt.Println(colorCyan + "Collecting hardware information..." + colorReset)

	hwInfo, err := collector.Collect()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%sFailed to collect hardware info:%s %v\n", colorRed, colorReset, err)
		return err
	}

	r := report.New(hwInfo)

	if err := report.Save(r, outputFile); err != nil {
		fmt.Fprintf(os.Stderr, "%sFailed to save report:%s %v\n", colorRed, colorReset, err)
		return err
	}

	fmt.Printf("%sReport saved to:%s %s\n", colorGreen, colorReset, r.Filename)
	fmt.Println(getSummary(hwInfo, r.Rating.Total))

	return nil
}

func runCompare(cmd *cobra.Command, args []string) error {
	fmt.Printf("%sLoading %d reports...%s\n", colorCyan, len(args), colorReset)

	comp, err := compare.Compare(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%sFailed to compare:%s %v\n", colorRed, colorReset, err)
		return err
	}

	output := compare.GenerateTable(comp)
	fmt.Println(output)

	return nil
}

func runList(cmd *cobra.Command, args []string) error {
	reports, err := report.List(listDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%sFailed to list:%s %v\n", colorRed, colorReset, err)
		return err
	}

	if len(reports) == 0 {
		fmt.Println(colorYellow + "No reports found" + colorReset)
		return nil
	}

	fmt.Printf("%sFound %d reports:%s\n", colorCyan, len(reports), colorReset)
	for i, r := range reports {
		fmt.Printf("  %d. %s\n", i+1, r)
	}

	return nil
}

func getSummary(hw *collector.HardwareInfo, score int) string {
	summary := ""
	summary += "\n" + colorCyan + colorBold + "=== HARDWARE SUMMARY ===" + colorReset + "\n\n"

	summary += colorCyan + "Hostname: " + colorReset + hw.Hostname + "\n"
	summary += colorCyan + "CPU: " + colorReset + fmt.Sprintf("%s (%d cores, %d threads)", hw.CPU.Model, hw.CPU.Cores, hw.CPU.Threads) + "\n"
	summary += colorCyan + "RAM: " + colorReset + fmt.Sprintf("%.1f GB", hw.Memory.TotalGB) + "\n"
	summary += colorCyan + "Storage: " + colorReset + getDiskSummary(hw.Disks) + "\n"
	summary += colorCyan + "GPU: " + colorReset + getGPUSummary(hw.GPU.GraphicsCards) + "\n"

	scoreBar := getScoreBar(score)
	summary += "\n" + scoreBar + "\n"

	return summary
}

func getDiskSummary(disks []collector.DiskInfo) string {
	var total string
	for _, d := range disks {
		if len(total) > 0 {
			total += ", "
		}
		total += fmt.Sprintf("%.0fGB %s", d.SizeGB, d.Type)
	}
	if total == "" {
		return "N/A"
	}
	return total
}

func getGPUSummary(cards []collector.GraphicsCardInfo) string {
	var total string
	for _, c := range cards {
		if len(total) > 0 {
			total += ", "
		}
		if c.VRAMGB > 0 {
			total += fmt.Sprintf("%s (%.0fGB)", c.Model, c.VRAMGB)
		} else {
			total += c.Model
		}
	}
	if total == "" {
		return "None"
	}
	return total
}

func getScoreBar(score int) string {
	filled := score / 2
	empty := 50 - filled
	bar := colorGreen + repeatStr("█", filled) + colorReset
	bar += colorYellow + repeatStr("█", empty) + colorReset
	bar += fmt.Sprintf(" %d/100", score)

	label := colorRed + "LOW"
	if score >= 40 {
		label = colorYellow + "AVERAGE"
	}
	if score >= 60 {
		label = colorCyan + "GOOD"
	}
	if score >= 80 {
		label = colorGreen + "EXCELLENT"
	}

	return colorBold + "Performance: " + colorReset + bar + " " + label + colorReset
}

func repeatStr(s string, count int) string {
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}