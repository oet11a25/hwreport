package collector

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type HardwareInfo struct {
	Timestamp  string          `json:"timestamp"`
	Hostname   string          `json:"hostname"`
	OS         OSInfo          `json:"os"`
	CPU        CPUInfo         `json:"cpu"`
	Memory     MemoryInfo      `json:"memory"`
	Disks       []DiskInfo     `json:"disks"`
	GPU        GPUInfo         `json:"gpu"`
	Network    []NetworkInfo  `json:"network"`
}

type OSInfo struct {
	Hostname      string `json:"hostname"`
	OS            string `json:"os"`
	Kernel        string `json:"kernel"`
	Architecture  string `json:"architecture"`
	Version       string `json:"version"`
}

type CPUInfo struct {
	Vendor     string   `json:"vendor"`
	Model      string   `json:"model"`
	Cores      int      `json:"cores"`
	Threads    int      `json:"threads"`
	MHz        float64  `json:"mhz"`
	Cache      int      `json:"cache"`
	PhysicalCores int  `json:"physical_cores"`
	LogicalCores int   `json:"logical_cores"`
}

type MemoryInfo struct {
	Total       uint64  `json:"total"`
	Available  uint64  `json:"available"`
	Used       uint64  `json:"used"`
	TotalGB    float64 `json:"total_gb"`
	AvailableGB float64 `json:"available_gb"`
	UsedGB     float64 `json:"used_gb"`
	PageSize   int64   `json:"page_size"`
}

type DiskInfo struct {
	Name       string  `json:"name"`
	Model      string  `json:"model"`
	Vendor     string  `json:"vendor"`
	SerialNum  string  `json:"serial_number,omitempty"`
	Size       uint64  `json:"size"`
	SizeGB     float64 `json:"size_gb"`
	Type       string  `json:"type"`
	StemDev    string  `json:"stemdev"`
	Rotational bool    `json:"rotational"`
	NumBlocks  int64   `json:"num_blocks"`
	BlockSize  int64   `json:"block_size"`
}

type GPUInfo struct {
	GraphicsCards []GraphicsCardInfo `json:"graphics_cards"`
}

type GraphicsCardInfo struct {
	Vendor    string  `json:"vendor"`
	Model     string  `json:"model"`
	Driver    string  `json:"driver"`
	VRAM      uint64  `json:"vram"`
	VRAMGB    float64 `json:"vram_gb"`
}

type NetworkInfo struct {
	Name    string   `json:"name"`
	MacAddr string   `json:"mac_address"`
	Speed  int      `json:"speed"`
	Ipv4   []string `json:"ipv4"`
	Ipv6   []string `json:"ipv6"`
}

func Collect() (*HardwareInfo, error) {
	info := &HardwareInfo{
		Timestamp: time.Now().Format("2006-01-02 15:04:05"),
	}

	goos := runtime.GOOS

	switch goos {
	case "linux":
		return collectLinux(info)
	case "windows":
		return collectWindows(info)
	case "darwin":
		return collectMacOS(info)
	default:
		return nil, fmt.Errorf("unsupported operating system: %s", goos)
	}
}

func collectLinux(info *HardwareInfo) (*HardwareInfo, error) {
	hostname, _ := os.Hostname()
	info.Hostname = hostname
	info.OS.OS = "Linux"
	info.OS.Kernel = getKernelVersion()
	info.OS.Architecture = runtime.GOARCH

	collectCPU_Linux(&info.CPU)
	collectMemory_Linux(&info.Memory)
	collectDisks_Linux(&info.Disks)
	collectGPU_Linux(&info.GPU)
	collectNetwork_Linux(&info.Network)

	return info, nil
}

func collectCPU_Linux(cpu *CPUInfo) {
	if data, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		scanner := bufio.NewScanner(bytes.NewReader(data))
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "model name") {
				parts := strings.SplitN(line, ":", 2)
				if len(parts) == 2 {
					cpu.Model = strings.TrimSpace(parts[1])
				}
			}
			if strings.HasPrefix(line, "vendor_id") {
				parts := strings.SplitN(line, ":", 2)
				if len(parts) == 2 {
					cpu.Vendor = strings.TrimSpace(parts[1])
				}
			}
			if strings.HasPrefix(line, "cpu MHz") {
				parts := strings.SplitN(line, ":", 2)
				if len(parts) == 2 {
					if mhz, _ := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64); mhz > 0 {
						cpu.MHz = mhz
					}
				}
			}
			if strings.HasPrefix(line, "cache size") {
				parts := strings.SplitN(line, ":", 2)
				if len(parts) == 2 {
					cacheStr := strings.TrimSpace(strings.Replace(parts[1], " KB", "", -1))
					if cache, _ := strconv.Atoi(cacheStr); cache > 0 {
						cpu.Cache = cache * 1024
					}
				}
			}
		}
	}

	cmd := exec.Command("nproc")
	if out, err := cmd.Output(); err == nil {
		if cores, _ := strconv.Atoi(strings.TrimSpace(string(out))); cores > 0 {
			cpu.Cores = cores
			cpu.PhysicalCores = cores
		}
	}

	cmd = exec.Command("getconf", "_NPROCESSORS_ONLN")
	if out, err := cmd.Output(); err == nil {
		if threads, _ := strconv.Atoi(strings.TrimSpace(string(out))); threads > 0 {
			cpu.Threads = threads
			cpu.LogicalCores = threads
		}
	}

	if cpu.Cores == 0 {
		cmd = exec.Command("grep", "-c", "^processor", "/proc/cpuinfo")
		if out, err := cmd.Output(); err == nil {
			if n, _ := strconv.Atoi(strings.TrimSpace(string(out))); n > 0 {
				cpu.Cores = n + 1
				cpu.PhysicalCores = n + 1
				cpu.Threads = n + 1
				cpu.LogicalCores = n + 1
			}
		}
	}

	if cpu.Model == "" {
		cmd = exec.Command("uname", "-m")
		if out, err := cmd.Output(); err == nil {
			cpu.Model = strings.TrimSpace(string(out))
		}
	}
}

func collectMemory_Linux(mem *MemoryInfo) {
	if data, err := os.ReadFile("/proc/meminfo"); err == nil {
		scanner := bufio.NewScanner(bytes.NewReader(data))
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "MemTotal:") {
				mem.Total = parseMeminfoLine(line)
			}
			if strings.HasPrefix(line, "MemAvailable:") {
				mem.Available = parseMeminfoLine(line)
			}
		}
	}

	if mem.Total == 0 {
		cmd := exec.Command("free", "-b")
		if out, err := cmd.Output(); err == nil {
			lines := strings.Split(string(out), "\n")
			for _, line := range lines {
				if strings.HasPrefix(line, "Mem:") {
parts := strings.Fields(line)
			if len(parts) >= 2 {
				if total, _ := strconv.ParseUint(parts[0], 10, 64); total > 0 {
							mem.Total = total
						}
						if avail, _ := strconv.ParseUint(parts[1], 10, 64); avail > 0 {
							mem.Available = avail
						}
					}
				}
			}
		}
	}

	if mem.Total > 0 {
		mem.TotalGB = float64(mem.Total) / (1024 * 1024 * 1024)
	}
	if mem.Available > 0 {
		mem.AvailableGB = float64(mem.Available) / (1024 * 1024 * 1024)
	}
	if mem.Total > 0 && mem.Available > 0 {
		mem.Used = mem.Total - mem.Available
		mem.UsedGB = float64(mem.Used) / (1024 * 1024 * 1024)
	}

	cmd := exec.Command("getconf", "PAGESIZE")
	if out, err := cmd.Output(); err == nil {
		if pageSize, _ := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64); pageSize > 0 {
			mem.PageSize = pageSize
		}
	}
}

func parseMeminfoLine(line string) uint64 {
	parts := strings.Fields(line)
	if len(parts) >= 2 {
		val := strings.TrimSpace(parts[1])
		if val == "" {
			return 0
		}
		if n, err := strconv.ParseUint(val, 10, 64); err == nil {
			return n * 1024
		}
	}
	return 0
}

func parseSizeString(sizeStr string) uint64 {
	sizeStr = strings.TrimSpace(sizeStr)
	if sizeStr == "" {
		return 0
	}
	suffixes := []string{"G", "M", "K", "T"}
	multipliers := []uint64{1024 * 1024 * 1024, 1024 * 1024, 1024, 1024 * 1024 * 1024 * 1024}
	for i, s := range suffixes {
		if strings.HasSuffix(sizeStr, s) {
			numStr := strings.TrimSuffix(sizeStr, s)
			numStr = strings.Replace(numStr, ".", "", 1)
			if num, err := strconv.ParseFloat(numStr, 64); err == nil {
				return uint64(num) * multipliers[i]
			}
		}
	}
	if n, err := strconv.ParseUint(sizeStr, 10, 64); err == nil {
		return n
	}
	return 0
}

func collectDisks_Linux(disks *[]DiskInfo) {
	cmd := exec.Command("lsblk", "-J", "-o", "NAME,MODEL,VENDOR,SERIAL,SIZE,TYPE,ROTA,SIZE,PKNAME")
	if out, err := cmd.Output(); err == nil {
		var result struct {
			BlockDevices []struct {
				Name       string `json:"name"`
				Model      string `json:"model"`
				Vendor    string `json:"vendor"`
				Serial    string `json:"serial"`
				Size      string `json:"size"`
				Type      string `json:"type"`
				Rotational int    `json:"rot"`
				ParentsKName string `json:"pkname"`
				Children  []struct {
					Name string `json:"name"`
				} `json:"children"`
			} `json:"blockdevices"`
		}
		if json.Unmarshal(out, &result) == nil {
			for _, d := range result.BlockDevices {
				if d.Type == "disk" {
					disk := DiskInfo{
						Name:    d.Name,
						Model:   d.Model,
						Vendor:  d.Vendor,
						SerialNum: d.Serial,
						Type:    "HDD",
						Rotational: d.Rotational == 1,
					}
					sizeBytes := parseSizeString(d.Size)
					if sizeBytes < 1000000000 && len(d.Children) == 0 {
						continue
					}
					disk.Size = sizeBytes
					disk.SizeGB = float64(sizeBytes) / (1024 * 1024 * 1024)
					if d.Rotational == 1 {
						disk.Type = "HDD"
					} else {
						disk.Type = "SSD"
					}
					*disks = append(*disks, disk)
				}
			}
			return
		}
	}

	cmd = exec.Command("lsblk", "-b", "-o", "NAME,SIZE,TYPE,ROTA")
	if out, err := cmd.Output(); err == nil {
		lines := strings.Split(string(out), "\n")
		for _, line := range lines {
			parts := strings.Fields(line)
			if len(parts) >= 4 && parts[2] == "disk" {
				size, _ := strconv.ParseUint(parts[1], 10, 64)
				rotational, _ := strconv.Atoi(parts[3])
				if size < 1000000000 {
					continue
				}
				disk := DiskInfo{
					Name:       parts[0],
					Size:       size,
					SizeGB:     float64(size) / (1024 * 1024 * 1024),
					Type:       "HDD",
					Rotational: rotational == 1,
				}
				if rotational == 0 {
					disk.Type = "SSD"
				}
				*disks = append(*disks, disk)
			}
		}
	}
}

func collectGPU_Linux(gpu *GPUInfo) {
	cmd := exec.Command("lspci", "-vmm")
	if out, err := cmd.Output(); err == nil {
		lines := strings.Split(string(out), "\n\n")
		for _, section := range lines {
			if strings.Contains(section, "VGA") || strings.Contains(section, "3D") {
				card := GraphicsCardInfo{}
				for _, line := range strings.Split(section, "\n") {
					if strings.HasPrefix(line, "Device:") {
						parts := strings.SplitN(line, ":", 2)
						if len(parts) == 2 {
							card.Model = strings.TrimSpace(parts[1])
						}
					}
					if strings.HasPrefix(line, "Vendor:") {
						parts := strings.SplitN(line, ":", 2)
						if len(parts) == 2 {
							card.Vendor = strings.TrimSpace(parts[1])
						}
					}
					if strings.HasPrefix(line, "Driver:") {
						parts := strings.SplitN(line, ":", 2)
						if len(parts) == 2 {
							card.Driver = strings.TrimSpace(parts[1])
						}
					}
				}
				if card.Model != "" {
					gpu.GraphicsCards = append(gpu.GraphicsCards, card)
				}
			}
		}
	}

	cmd = exec.Command("lspci", "-nnk")
	if out, err := cmd.Output(); err == nil {
		lines := strings.Split(string(out), "\n")
		for _, line := range lines {
			if strings.Contains(line, "VGA") || strings.Contains(line, "3D controller") {
				if idx := strings.Index(line, "] "); idx > 0 {
					model := strings.TrimSpace(line[idx+2:])
					found := false
					for _, c := range gpu.GraphicsCards {
						if c.Model == model || c.Model == "" {
							found = true
							break
						}
					}
					if !found {
						gpu.GraphicsCards = append(gpu.GraphicsCards, GraphicsCardInfo{Model: model})
					}
				}
			}
		}
	}
}

func collectNetwork_Linux(nics *[]NetworkInfo) {
	cmd := exec.Command("ip", "link", "show")
	if out, err := cmd.Output(); err == nil {
		lines := strings.Split(string(out), "\n")
		var currentNic NetworkInfo
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "") && !strings.HasPrefix(line, " ") {
				if currentNic.Name != "" {
					*nics = append(*nics, currentNic)
				}
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					currentNic = NetworkInfo{Name: strings.TrimSuffix(parts[1], ":")}
				}
			}
			if strings.HasPrefix(line, "link/ether") || strings.HasPrefix(line, "link/if") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					currentNic.MacAddr = parts[1]
				}
			}
		}
		if currentNic.Name != "" {
			*nics = append(*nics, currentNic)
		}
	}
}

func collectWindows(info *HardwareInfo) (*HardwareInfo, error) {
	hostname, _ := os.Hostname()
	info.Hostname = hostname
	info.OS.OS = "Windows"
	info.OS.Architecture = runtime.GOARCH

	collectCPU_Windows(&info.CPU)
	collectMemory_Windows(&info.Memory)
	collectDisks_Windows(&info.Disks)
	collectGPU_Windows(&info.GPU)

	return info, nil
}

func collectCPU_Windows(cpu *CPUInfo) {
	cmd := exec.Command("wmic", "cpu", "get", "Name,Vendor,MaxClockSpeed,NumberOfCores,NumberOfLogicalProcessors,CacheSize", "/format:list")
	if out, err := cmd.Output(); err == nil {
		scanner := bufio.NewScanner(bytes.NewReader(out))
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "Name=") {
				cpu.Model = strings.TrimPrefix(line, "Name=")
			}
			if strings.HasPrefix(line, "Vendor=") {
				cpu.Vendor = strings.TrimPrefix(line, "Vendor=")
			}
			if strings.HasPrefix(line, "MaxClockSpeed=") {
				if mhz, _ := strconv.ParseFloat(strings.TrimPrefix(line, "MaxClockSpeed="), 64); mhz > 0 {
					cpu.MHz = mhz
				}
			}
			if strings.HasPrefix(line, "NumberOfCores=") {
				if cores, _ := strconv.Atoi(strings.TrimPrefix(line, "NumberOfCores=")); cores > 0 {
					cpu.Cores = cores
					cpu.PhysicalCores = cores
				}
			}
			if strings.HasPrefix(line, "NumberOfLogicalProcessors=") {
				if threads, _ := strconv.Atoi(strings.TrimPrefix(line, "NumberOfLogicalProcessors=")); threads > 0 {
					cpu.Threads = threads
					cpu.LogicalCores = threads
				}
			}
			if strings.HasPrefix(line, "CacheSize=") {
				if cache, _ := strconv.Atoi(strings.TrimPrefix(line, "CacheSize=")); cache > 0 {
					cpu.Cache = cache * 1024
				}
			}
		}
	}
}

func collectMemory_Windows(mem *MemoryInfo) {
	cmd := exec.Command("wmic", "OS", "get", "FreePhysicalMemory,TotalVisibleMemorySize", "/format:list")
	if out, err := cmd.Output(); err == nil {
		scanner := bufio.NewScanner(bytes.NewReader(out))
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "FreePhysicalMemory=") {
				if free, _ := strconv.ParseUint(strings.TrimPrefix(line, "FreePhysicalMemory="), 10, 64); free > 0 {
					mem.Available = free * 1024
					mem.AvailableGB = float64(mem.Available) / (1024 * 1024 * 1024)
				}
			}
			if strings.HasPrefix(line, "TotalVisibleMemorySize=") {
				if total, _ := strconv.ParseUint(strings.TrimPrefix(line, "TotalVisibleMemorySize="), 10, 64); total > 0 {
					mem.Total = total * 1024
					mem.TotalGB = float64(mem.Total) / (1024 * 1024 * 1024)
				}
			}
		}
	}
	if mem.Total > 0 && mem.Available > 0 {
		mem.Used = mem.Total - mem.Available
		mem.UsedGB = float64(mem.Used) / (1024 * 1024 * 1024)
	}
}

func collectDisks_Windows(disks *[]DiskInfo) {
	cmd := exec.Command("wmic", "diskdrive", "get", "Model,Size,Size,MediaType,SerialNumber", "/format:list")
	if out, err := cmd.Output(); err == nil {
		scanner := bufio.NewScanner(bytes.NewReader(out))
		var current DiskInfo
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "Model=") {
				if current.Model != "" {
					*disks = append(*disks, current)
				}
				current = DiskInfo{Model: strings.TrimPrefix(line, "Model=")}
			}
			if strings.HasPrefix(line, "Size=") {
				if size, _ := strconv.ParseUint(strings.TrimPrefix(line, "Size="), 10, 64); size > 0 {
					current.Size = size
					current.SizeGB = float64(size) / (1024 * 1024 * 1024)
				}
			}
			if strings.HasPrefix(line, "MediaType=") {
				mediaType := strings.TrimPrefix(line, "MediaType=")
				if strings.Contains(mediaType, "Solid") {
					current.Type = "SSD"
					current.Rotational = false
				} else {
					current.Type = "HDD"
					current.Rotational = true
				}
			}
		}
		if current.Model != "" {
			*disks = append(*disks, current)
		}
	}
}

func collectGPU_Windows(gpu *GPUInfo) {
	cmd := exec.Command("wmic", "videocontroller", "get", "Name,DriverVersion,AdapterRAM", "/format:list")
	if out, err := cmd.Output(); err == nil {
		scanner := bufio.NewScanner(bytes.NewReader(out))
		var current GraphicsCardInfo
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "Name=") {
				if current.Model != "" {
					gpu.GraphicsCards = append(gpu.GraphicsCards, current)
				}
				current = GraphicsCardInfo{Model: strings.TrimPrefix(line, "Name=")}
			}
			if strings.HasPrefix(line, "DriverVersion=") {
				current.Driver = strings.TrimPrefix(line, "DriverVersion=")
			}
			if strings.HasPrefix(line, "AdapterRAM=") {
				if vram, _ := strconv.ParseUint(strings.TrimPrefix(line, "AdapterRAM="), 10, 64); vram > 0 {
					current.VRAM = vram
					current.VRAMGB = float64(vram) / (1024 * 1024 * 1024)
				}
			}
		}
		if current.Model != "" {
			gpu.GraphicsCards = append(gpu.GraphicsCards, current)
		}
	}
}

func collectMacOS(info *HardwareInfo) (*HardwareInfo, error) {
	hostname, _ := os.Hostname()
	info.Hostname = hostname
	info.OS.OS = "macOS"
	info.OS.Architecture = runtime.GOARCH

	collectCPU_MacOS(&info.CPU)
	collectMemory_MacOS(&info.Memory)
	collectDisks_MacOS(&info.Disks)
	collectGPU_MacOS(&info.GPU)

	return info, nil
}

func collectCPU_MacOS(cpu *CPUInfo) {
	cmd := exec.Command("sysctl", "-n", "machdep.cpu.brand_string")
	if out, err := cmd.Output(); err == nil {
		cpu.Model = strings.TrimSpace(string(out))
	}

	cmd = exec.Command("sysctl", "-n", "hw.ncpu")
	if out, err := cmd.Output(); err == nil {
		if n, _ := strconv.Atoi(strings.TrimSpace(string(out))); n > 0 {
			cpu.Cores = n
			cpu.PhysicalCores = n
			cpu.Threads = n
			cpu.LogicalCores = n
		}
	}

	cmd = exec.Command("sysctl", "-n", "hw.l3cachesize")
	if out, err := cmd.Output(); err == nil {
		if n, _ := strconv.Atoi(strings.TrimSpace(string(out))); n > 0 {
			cpu.Cache = n
		}
	}

	cmd = exec.Command("sysctl", "-n", "hw.cpufrequency")
	if out, err := cmd.Output(); err == nil {
		if n, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64); n > 0 {
			cpu.MHz = n / 1000000
		}
	}
}

func collectMemory_MacOS(mem *MemoryInfo) {
	cmd := exec.Command("sysctl", "-n", "hw.memsize")
	if out, err := cmd.Output(); err == nil {
		if n, _ := strconv.ParseUint(strings.TrimSpace(string(out)), 10, 64); n > 0 {
			mem.Total = n
			mem.TotalGB = float64(n) / (1024 * 1024 * 1024)
		}
	}

	cmd = exec.Command("vm_stat")
	if out, err := cmd.Output(); err == nil {
		scanner := bufio.NewScanner(bytes.NewReader(out))
		for scanner.Scan() {
			line := scanner.Text()
			if strings.Contains(line, "Pages free:") {
				parts := strings.Fields(line)
				if len(parts) >= 3 {
					if free, _ := strconv.ParseUint(strings.TrimSuffix(parts[2], "."), 10, 64); free > 0 {
						mem.Available = free * 4096
						mem.AvailableGB = float64(mem.Available) / (1024 * 1024 * 1024)
					}
				}
			}
		}
	}

	if mem.Total > 0 && mem.Available > 0 {
		mem.Used = mem.Total - mem.Available
		mem.UsedGB = float64(mem.Used) / (1024 * 1024 * 1024)
	}
}

func collectDisks_MacOS(disks *[]DiskInfo) {
	cmd := exec.Command("diskutil", "list")
	if out, err := cmd.Output(); err == nil {
		lines := strings.Split(string(out), "\n")
		for _, line := range lines {
			if strings.Contains(line, "Apple_APFS") || strings.Contains(line, "Apple_HFS") {
				parts := strings.Fields(line)
				if len(parts) >= 5 {
					sizeStr := parts[3]
					disk := DiskInfo{
						Name: parts[0],
						Type: "SSD",
					}
					if size, err := strconv.ParseUint(strings.Replace(sizeStr, "GB", "", -1), 10, 64); err == nil {
						disk.Size = size * 1024 * 1024 * 1024
						disk.SizeGB = float64(size)
					}
					*disks = append(*disks, disk)
				}
			}
		}
	}
}

func collectGPU_MacOS(gpu *GPUInfo) {
	cmd := exec.Command("system_profiler", "SPDisplaysDataType")
	if out, err := cmd.Output(); err == nil {
		lines := strings.Split(string(out), "\n")
		var current GraphicsCardInfo
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "Chipset Model:") {
				if current.Model != "" {
					gpu.GraphicsCards = append(gpu.GraphicsCards, current)
				}
				current = GraphicsCardInfo{Model: strings.TrimPrefix(line, "Chipset Model:")}
			}
			if strings.HasPrefix(line, "VRAM") && !strings.Contains(line, "MB") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					if vram, _ := strconv.ParseFloat(parts[1], 64); vram > 0 {
						current.VRAMGB = vram
						current.VRAM = uint64(vram * 1024 * 1024 * 1024)
					}
				}
			}
		}
		if current.Model != "" {
			gpu.GraphicsCards = append(gpu.GraphicsCards, current)
		}
	}
}

func getKernelVersion() string {
	cmd := exec.Command("uname", "-r")
	if out, err := cmd.Output(); err == nil {
		return strings.TrimSpace(string(out))
	}
	return "unknown"
}