package utils

import (
	"encoding/csv"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"time"
)

const (
	defaultOutput         = "result.csv"
	maxDelay              = 9999 * time.Millisecond
	minDelay              = 0 * time.Millisecond
	maxLossRate   float32 = 1.0
)

var (
	InputMaxDelay    = maxDelay
	InputMinDelay    = minDelay
	InputMaxLossRate = maxLossRate
	Output           = defaultOutput
	PrintNum         = 10
	Debug            = false // Whether debug mode is enabled
)

// Whether to skip printing test results
func NoPrintResult() bool {
	return PrintNum == 0
}

// Whether to skip writing output to file
func noOutput() bool {
	return Output == "" || Output == " "
}

type PingData struct {
	IP       *net.IPAddr
	Sended   int
	Received int
	Delay    time.Duration
	Colo     string
}

type CloudflareIPData struct {
	*PingData
	lossRate      float32
	DownloadSpeed float64
}

// Calculate packet loss rate
func (cf *CloudflareIPData) getLossRate() float32 {
	if cf.lossRate == 0 {
		pingLost := cf.Sended - cf.Received
		cf.lossRate = float32(pingLost) / float32(cf.Sended)
	}
	return cf.lossRate
}

func (cf *CloudflareIPData) toString() []string {
	result := make([]string, 7)
	result[0] = cf.IP.String()
	result[1] = strconv.Itoa(cf.Sended)
	result[2] = strconv.Itoa(cf.Received)
	result[3] = strconv.FormatFloat(float64(cf.getLossRate()), 'f', 2, 32)
	result[4] = strconv.FormatFloat(cf.Delay.Seconds()*1000, 'f', 2, 32)
	result[5] = strconv.FormatFloat(cf.DownloadSpeed/1024/1024, 'f', 2, 32)
	// Use "N/A" when Colo is empty
	if cf.Colo == "" {
		result[6] = "N/A"
	} else {
		result[6] = cf.Colo
	}
	return result
}

func ExportCsv(data []CloudflareIPData) {
	if noOutput() || len(data) == 0 {
		return
	}
	fp, err := os.Create(Output)
	if err != nil {
		log.Fatalf("Failed to create file [%s]: %v", Output, err)
		return
	}
	defer fp.Close()
	w := csv.NewWriter(fp) // Create a new CSV writer stream
	_ = w.Write([]string{"IP Address", "Sent", "Received", "Loss Rate", "Avg Delay", "Download Speed (MB/s)", "Colo"})
	_ = w.WriteAll(convertToString(data))
	w.Flush()
}

func convertToString(data []CloudflareIPData) [][]string {
	result := make([][]string, 0)
	for _, v := range data {
		result = append(result, v.toString())
	}
	return result
}

// Sort by packet loss rate and latency
type PingDelaySet []CloudflareIPData

// Filter by latency bounds
func (s PingDelaySet) FilterDelay() (data PingDelaySet) {
	if InputMaxDelay > maxDelay || InputMinDelay < minDelay { // Do not filter if input latency bounds are outside the default range
		return s
	}
	if InputMaxDelay == maxDelay && InputMinDelay == minDelay { // Do not filter if input latency bounds are at their defaults
		return s
	}
	for _, v := range s {
		if v.Delay > InputMaxDelay { // Upper average latency limit; subsequent items also exceed it, so break
			break
		}
		if v.Delay < InputMinDelay { // Lower average latency limit; skip items below the minimum
			continue
		}
		data = append(data, v) // Append IP if latency meets the condition
	}
	return
}

// Filter by packet loss rate
func (s PingDelaySet) FilterLossRate() (data PingDelaySet) {
	if InputMaxLossRate >= maxLossRate { // Do not filter if input loss rate is at its default
		return s
	}
	for _, v := range s {
		if v.getLossRate() > InputMaxLossRate { // Upper packet loss rate limit
			break
		}
		data = append(data, v) // Append IP if loss rate meets the condition
	}
	return
}

func (s PingDelaySet) Len() int {
	return len(s)
}
func (s PingDelaySet) Less(i, j int) bool {
	iRate, jRate := s[i].getLossRate(), s[j].getLossRate()
	if iRate != jRate {
		return iRate < jRate
	}
	return s[i].Delay < s[j].Delay
}
func (s PingDelaySet) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

// Sort by download speed
type DownloadSpeedSet []CloudflareIPData

func (s DownloadSpeedSet) Len() int {
	return len(s)
}
func (s DownloadSpeedSet) Less(i, j int) bool {
	return s[i].DownloadSpeed > s[j].DownloadSpeed
}
func (s DownloadSpeedSet) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

func (s DownloadSpeedSet) Print() {
	if NoPrintResult() {
		return
	}
	if len(s) <= 0 { // Continue only when IP slice length (count) > 0
		fmt.Println("\n[Info] Full speed test result contains 0 IPs, skipping output.")
		return
	}
	dateString := convertToString(s) // Convert to 2D slice [][]string
	if len(dateString) < PrintNum {  // If fewer IPs than PrintNum, print only available count
		PrintNum = len(dateString)
	}
	headFormat := "%-18s%-8s%-8s%-8s%-10s%-16s%-8s\n"
	dataFormat := "%-18s%-8s%-8s%-8s%-10s%-16s%-8s\n"
	for i := 0; i < PrintNum; i++ { // Adjust column spacing if any printed IP is IPv6
		if len(dateString[i][0]) > 15 {
			headFormat = "%-42s%-8s%-8s%-8s%-10s%-16s%-8s\n"
			dataFormat = "%-42s%-8s%-8s%-8s%-10s%-16s%-8s\n"
			break
		}
	}
	Cyan.Printf(headFormat, "IP Address", "Sent", "Recv", "Loss", "Avg(ms)", "Speed(MB/s)", "Colo")
	for i := 0; i < PrintNum; i++ {
		fmt.Printf(dataFormat, dateString[i][0], dateString[i][1], dateString[i][2], dateString[i][3], dateString[i][4], dateString[i][5], dateString[i][6])
	}
	if !noOutput() {
		fmt.Printf("\nFull speed test results have been written to %v. You can view it with a text editor or spreadsheet app.\n", Output)
	}
}
