package rating

import (
	"math"

	"hwreport/collector"
)

type Score struct {
	Total        int     `json:"total"`
	CPU          int     `json:"cpu"`
	RAM          int     `json:"ram"`
	Disk         int     `json:"disk"`
	GPU          int     `json:"gpu"`
	Breakdown    string  `json:"breakdown"`
}

const (
	cpuWeight    = 30
	ramWeight    = 25
	diskWeight  = 25
	gpuWeight    = 20
)

func Calculate(info *collector.HardwareInfo) *Score {
	score := &Score{}

	score.CPU = calculateCPU(info)
	score.RAM = calculateRAM(info)
	score.Disk = calculateDisk(info)
	score.GPU = calculateGPU(info)

	score.Total = weightedSum(score.CPU, score.RAM, score.Disk, score.GPU)

	score.Breakdown = generateBreakdown(info, score)

	return score
}

func calculateCPU(info *collector.HardwareInfo) int {
	cores := float64(info.CPU.Cores)
	threads := float64(info.CPU.Threads)
	mhz := info.CPU.MHz

	if mhz < 100 {
		mhz = 2400
	}

	baseScore := (cores * 0.4) + (threads * 0.3) + (mhz/100 * 0.3)
	normalized := math.Min(baseScore/50*100, 100)

	return int(math.Round(normalized))
}

func calculateRAM(info *collector.HardwareInfo) int {
	totalGB := info.Memory.TotalGB

	normalized := math.Min(totalGB/64*100, 100)

	return int(math.Round(normalized))
}

func calculateDisk(info *collector.HardwareInfo) int {
	if len(info.Disks) == 0 {
		return 0
	}

	var totalSizeGB float64
	var ssdCount int
	var hddCount int

	for _, disk := range info.Disks {
		if disk.SizeGB > 0 {
			totalSizeGB += disk.SizeGB
			if disk.Type == "SSD" {
				ssdCount++
			} else {
				hddCount++
			}
		}
	}

	if totalSizeGB == 0 {
		return 0
	}

	sizeScore := math.Min(totalSizeGB/2000*60, 60)

	var typeBonus float64
	if ssdCount > 0 && hddCount == 0 {
		typeBonus = 40
	} else if ssdCount > 0 {
		typeBonus = 25
	} else {
		typeBonus = 10
	}

	normalized := math.Min(sizeScore+typeBonus, 100)

	return int(math.Round(normalized))
}

func calculateGPU(info *collector.HardwareInfo) int {
	if len(info.GPU.GraphicsCards) == 0 {
		return 10
	}

	var maxVRAM float64
	for _, card := range info.GPU.GraphicsCards {
		if card.VRAMGB > maxVRAM {
			maxVRAM = card.VRAMGB
		}
	}

	normalized := math.Min(maxVRAM/16*100, 100)

	if normalized < 10 {
		normalized = 20
	} else if normalized < 30 {
		normalized = 40
	}

	return int(math.Round(normalized))
}

func weightedSum(cpu, ram, disk, gpu int) int {
	cpuScore := float64(cpu) * cpuWeight / 100
	ramScore := float64(ram) * ramWeight / 100
	diskScore := float64(disk) * diskWeight / 100
	gpuScore := float64(gpu) * gpuWeight / 100

	total := cpuScore + ramScore + diskScore + gpuScore

	return int(math.Round(total))
}

func generateBreakdown(info *collector.HardwareInfo, score *Score) string {
	return ""
}