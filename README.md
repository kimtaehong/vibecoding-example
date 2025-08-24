# Process and Network Monitor

A cross-platform Go application for monitoring system processes and network connections on macOS and Windows.

## Features

- List all running processes with PID, name, and status
- Display network connections with local/remote addresses and status
- Show detailed process information including:
  - Command line arguments
  - Thread count
  - Memory usage
  - CPU usage
  - Parent process ID (PPID)
  - Creation time

## Installation

1. Ensure Go is installed (version 1.21 or later)
2. Clone or download this project
3. Install dependencies:
   ```bash
   go mod tidy
   ```
4. Build the application:
   ```bash
   go build -o process-monitor
   ```

## Usage

Run the application:
```bash
./process-monitor  # On macOS/Linux
process-monitor.exe  # On Windows
```

Available commands:
- `ps` - List all processes
- `net` - List network connections  
- `detail <PID>` - Show detailed information for a specific process
- `exit` - Exit the program

### Examples

```
> ps
PID      NAME                 STATUS
------------------------------------------------------------
1        launchd              running
2        kernel_task          running
...

> net
PID      TYPE   LOCAL                     REMOTE                    STATUS
------------------------------------------------------------------------------------------
12345    tcp4   192.168.1.100:22         192.168.1.200:54321      ESTABLISHED
...

> detail 1234
=== Process Details for PID 1234 ===
Name:         chrome
PID:          1234
PPID:         890
Status:       running
Command Line: /Applications/Chrome.app/Contents/MacOS/Chrome --flag1 --flag2
Threads:      25
Memory:       RSS: 524288 KB, VMS: 1048576 KB
CPU:          5.23%
Created:      1692345678
```

## Dependencies

- [gopsutil](https://github.com/shirou/gopsutil) - Cross-platform library for retrieving system information

## Platform Support

- macOS (tested)
- Windows (supported)
- Linux (should work but not extensively tested)