package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	statsURL = "http://srv.msk01.gigacorp.local/_stats"

	loadAvgThreshold   = 30.0
	memUsageThreshold  = 0.8 // 80%
	diskUsageThreshold = 0.9 // 90%
	netUsageThreshold  = 0.9 // 90%

	bytesInMB  = 1024 * 1024
	bitsInByte = 8
)

// счётчик неудачных попыток получить статистику
var errorCount int

func main() {
	client := &http.Client{
		Timeout: 3 * time.Second,
	}

	// простой бесконечный мониторинг с паузой
	for {
		checkStats(client)
		time.Sleep(5 * time.Second)
	}
}

// один опрос сервера + все проверки
func checkStats(client *http.Client) {
	resp, err := client.Get(statsURL)
	if err != nil {
		registerError()
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		registerError()
		return
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		registerError()
		return
	}

	body := strings.TrimSpace(string(bodyBytes))
	parts := strings.Split(body, ",")
	if len(parts) != 7 {
		registerError()
		return
	}

	vals := make([]float64, 7)
	for i, p := range parts {
		p = strings.TrimSpace(p)
		v, err := strconv.ParseFloat(p, 64)
		if err != nil {
			registerError()
			return
		}
		vals[i] = v
	}

	loadAvg := vals[0]
	totalMem := vals[1]
	usedMem := vals[2]
	totalDisk := vals[3]
	usedDisk := vals[4]
	netCap := vals[5]
	netUsed := vals[6]

	// 1. Load Average
	if loadAvg > loadAvgThreshold {
		// выводим исходное значение как в ответе
		fmt.Printf("Load Average is too high: %s\n", strings.TrimSpace(parts[0]))
	}

	// 2. Память
	if totalMem > 0 {
		memUsage := usedMem / totalMem
		if memUsage > memUsageThreshold {
			percent := int(usedMem * 100 / totalMem)
			fmt.Printf("Memory usage too high: %d%%\n", percent)
		}
	}

	// 3. Диск
	if totalDisk > 0 {
		diskUsage := usedDisk / totalDisk
		if diskUsage > diskUsageThreshold {
			freeBytes := totalDisk - usedDisk
			if freeBytes < 0 {
				freeBytes = 0
			}
			mbLeft := int(freeBytes) / bytesInMB
			fmt.Printf("Free disk space is too low: %d Mb left\n", mbLeft)
		}
	}

	// 4. Сеть
	if netCap > 0 {
		netUsage := netUsed / netCap
		if netUsage > netUsageThreshold {
			freeBytes := netCap - netUsed
			if freeBytes < 0 {
				freeBytes = 0
			}
			// байты -> биты -> мегабиты/с
			freeMbit := int(freeBytes*bitsInByte) / bytesInMB
			fmt.Printf("Network bandwidth usage high: %d Mbit/s available\n", freeMbit)
		}
	}
}

// обработка ошибок получения статистики
func registerError() {
	errorCount++
	if errorCount >= 3 {
		fmt.Println("Unable to fetch server statistic")
	}
}
