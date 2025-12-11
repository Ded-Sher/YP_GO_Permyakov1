package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	serverURL = "http://srv.msk01.gigacorp.local/_stats"

	loadAvgThreshold   = 30.0  // Load Average > 30
	memUsageThreshold  = 0.80  // > 80% RAM
	diskUsageThreshold = 0.90  // > 90% disk used
	netUsageThreshold  = 0.90  // > 90% net used
	maxErrors          = 3
)

func main() {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	errorsInARow := 0

	for {
		err := pollOnce(client, os.Stdout)
		if err != nil {
			errorsInARow++
			if errorsInARow >= maxErrors {
				fmt.Fprintln(os.Stdout, "Unable to fetch server statistic.")
				return
			}
		} else {
			errorsInARow = 0
		}

		time.Sleep(1 * time.Second)
	}
}

// один опрос сервера и вывод всех нужных сообщений
func pollOnce(client *http.Client, out io.Writer) error {
	resp, err := client.Get(serverURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	line := strings.TrimSpace(string(body))
	if line == "" {
		return fmt.Errorf("empty body")
	}

	parts := strings.Split(line, ",")
	if len(parts) != 7 {
		return fmt.Errorf("unexpected fields count: %d", len(parts))
	}

	vals := make([]int64, 7)
	for i, p := range parts {
		v, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
		if err != nil {
			return fmt.Errorf("parse error: %w", err)
		}
		vals[i] = v
	}

	loadAvg := float64(vals[0])

	memTotal := float64(vals[1])
	memUsed := float64(vals[2])

	diskTotal := float64(vals[3])
	diskUsed := float64(vals[4])

	netCapacity := float64(vals[5])
	netUsed := float64(vals[6])

	// Load Average
	if loadAvg > loadAvgThreshold {
		fmt.Fprintf(out, "Load Average is too high: %d\n", int64(loadAvg))
	}

	// RAM usage
	if memTotal > 0 {
		usage := memUsed / memTotal
		if usage > memUsageThreshold {
			percent := int64(usage * 100)
			fmt.Fprintf(out, "Memory usage too high: %d%%\n", percent)
		}
	}

	// Disk space (оставшиеся мегабайты считаем через 1024*1024, как в тестах)
	if diskTotal > 0 {
		usedFrac := diskUsed / diskTotal
		if usedFrac > diskUsageThreshold {
			freeBytes := diskTotal - diskUsed
			mbLeft := int64(freeBytes / (1024 * 1024))
			fmt.Fprintf(out, "Free disk space is too low: %d Mb left\n", mbLeft)
		}
	}

	// Network bandwidth (свободную полосу считаем в "мегабайтах" через 1e6)
	if netCapacity > 0 {
		usedFrac := netUsed / netCapacity
		if usedFrac > netUsageThreshold {
			freeBytes := netCapacity - netUsed
			availableMbit := int64(freeBytes / 1_000_000)
			fmt.Fprintf(out, "Network bandwidth usage high: %d Mbit/s available\n", availableMbit)
		}
	}

	return nil
}
