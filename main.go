package main

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	
	fmt.Printf("Process and Network Monitor (OS: %s)\n", runtime.GOOS)
	fmt.Println("Commands:")
	fmt.Println("  ps - List all processes")
	fmt.Println("  net - List network connections")
	fmt.Println("  detail <PID> - Show detailed process information")
	fmt.Println("  exit - Exit program")
	fmt.Print("\n> ")

	for scanner.Scan() {
		command := strings.TrimSpace(scanner.Text())
		
		if command == "exit" {
			break
		}
		
		parts := strings.Split(command, " ")
		
		switch parts[0] {
		case "ps":
			listProcesses()
		case "net":
			listNetworkConnections()
		case "detail":
			if len(parts) > 1 {
				if pid, err := strconv.Atoi(parts[1]); err == nil {
					showProcessDetail(int32(pid))
				} else {
					fmt.Println("Invalid PID. Please provide a numeric PID.")
				}
			} else {
				fmt.Println("Usage: detail <PID>")
			}
		default:
			fmt.Printf("Unknown command: %s\n", command)
		}
		
		fmt.Print("\n> ")
	}
}

func listProcesses() {
	processes, err := process.Processes()
	if err != nil {
		fmt.Printf("Error getting processes: %v\n", err)
		return
	}

	fmt.Printf("%-8s %-20s %-s\n", "PID", "NAME", "STATUS")
	fmt.Println(strings.Repeat("-", 60))

	for _, p := range processes {
		name, err := p.Name()
		if err != nil {
			continue
		}
		
		status, err := p.Status()
		if err != nil {
			status = []string{"unknown"}
		}

		fmt.Printf("%-8d %-20s %-s\n", p.Pid, name, strings.Join(status, ","))
	}
}

func listNetworkConnections() {
	connections, err := net.Connections("all")
	if err != nil {
		fmt.Printf("Error getting network connections: %v\n", err)
		return
	}

	fmt.Printf("%-8s %-6s %-25s %-25s %-10s\n", "PID", "TYPE", "LOCAL", "REMOTE", "STATUS")
	fmt.Println(strings.Repeat("-", 90))

	for _, conn := range connections {
		localAddr := fmt.Sprintf("%s:%d", conn.Laddr.IP, conn.Laddr.Port)
		remoteAddr := fmt.Sprintf("%s:%d", conn.Raddr.IP, conn.Raddr.Port)
		
		if conn.Raddr.IP == "" {
			remoteAddr = "-"
		}

		fmt.Printf("%-8d %-6s %-25s %-25s %-10s\n", 
			conn.Pid, conn.Type, localAddr, remoteAddr, conn.Status)
	}
}

func showProcessDetail(pid int32) {
	p, err := process.NewProcess(pid)
	if err != nil {
		fmt.Printf("Error getting process with PID %d: %v\n", pid, err)
		return
	}

	name, err := p.Name()
	if err != nil {
		fmt.Printf("Error getting process name: %v\n", err)
		return
	}

	cmdline, err := p.Cmdline()
	if err != nil {
		cmdline = "N/A"
	}

	ppid, err := p.Ppid()
	if err != nil {
		ppid = 0
	}

	status, err := p.Status()
	if err != nil {
		status = []string{"unknown"}
	}

	createTime, err := p.CreateTime()
	if err != nil {
		createTime = 0
	}

	memInfo, err := p.MemoryInfo()
	memUsage := "N/A"
	if err == nil {
		memUsage = fmt.Sprintf("RSS: %d KB, VMS: %d KB", 
			memInfo.RSS/1024, memInfo.VMS/1024)
	}

	cpuPercent, err := p.CPUPercent()
	if err != nil {
		cpuPercent = 0.0
	}

	numThreads, err := p.NumThreads()
	if err != nil {
		numThreads = 0
	}

	fmt.Printf("\n=== Process Details for PID %d ===\n", pid)
	fmt.Printf("Name:         %s\n", name)
	fmt.Printf("PID:          %d\n", pid)
	fmt.Printf("PPID:         %d\n", ppid)
	fmt.Printf("Status:       %s\n", strings.Join(status, ","))
	fmt.Printf("Command Line: %s\n", cmdline)
	fmt.Printf("Threads:      %d\n", numThreads)
	fmt.Printf("Memory:       %s\n", memUsage)
	fmt.Printf("CPU:          %.2f%%\n", cpuPercent)
	fmt.Printf("Created:      %d\n", createTime)

	if runtime.GOOS == "windows" {
		showWindowsSpecificInfo(p)
	} else {
		showUnixSpecificInfo(p)
	}
}

func showWindowsSpecificInfo(p *process.Process) {
	fmt.Println("\n--- Windows Specific Info ---")
	
	exe, err := p.Exe()
	if err == nil {
		fmt.Printf("Executable:   %s\n", exe)
	}
}

func showUnixSpecificInfo(p *process.Process) {
	fmt.Println("\n--- Unix/macOS Specific Info ---")
	
	exe, err := p.Exe()
	if err == nil {
		fmt.Printf("Executable:   %s\n", exe)
	}

	uids, err := p.Uids()
	if err == nil && len(uids) > 0 {
		fmt.Printf("User IDs:     %v\n", uids)
	}

	gids, err := p.Gids()
	if err == nil && len(gids) > 0 {
		fmt.Printf("Group IDs:    %v\n", gids)
	}
}