package task

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/XIU2/CloudflareSpeedTest/utils"

	"github.com/VividCortex/ewma"
)

const (
	bufferSize                     = 1024
	defaultURL                     = "https://cf.xiu2.xyz/url"
	defaultTimeout                 = 10 * time.Second
	defaultDisableDownload         = false
	defaultTestNum                 = 10
	defaultMinSpeed        float64 = 0.0
)

var (
	URL     = defaultURL
	Timeout = defaultTimeout
	Disable = defaultDisableDownload

	TestCount = defaultTestNum
	MinSpeed  = defaultMinSpeed
)

func checkDownloadDefault() {
	if URL == "" {
		URL = defaultURL
	}
	if Timeout <= 0 {
		Timeout = defaultTimeout
	}
	if TestCount <= 0 {
		TestCount = defaultTestNum
	}
	if MinSpeed <= 0.0 {
		MinSpeed = defaultMinSpeed
	}
}

func TestDownloadSpeed(ipSet utils.PingDelaySet) (speedSet utils.DownloadSpeedSet) {
	checkDownloadDefault()
	if Disable {
		return utils.DownloadSpeedSet(ipSet)
	}
	if len(ipSet) <= 0 { // Only run download speed tests when IP count > 0
		utils.Yellow.Println("[Info] Latency test result contains 0 IPs, skipping download speed test.")
		return
	}
	testNum := TestCount                        // Queue size defaults to the download test count (-dn)
	if len(ipSet) < TestCount || MinSpeed > 0 { // If fewer filtered IPs than -dn, or if a lower speed limit (-sl) is set (may need to test all IPs until enough qualify or all finish), set queue size to the IP count
		testNum = len(ipSet)
	}
	if testNum < TestCount { // If queue size is smaller than -dn, adjust -dn to match the queue size
		TestCount = testNum
	}

	utils.Cyan.Printf("Starting download speed test (min speed: %.2f MB/s, count: %d, queue: %d)\n", MinSpeed, TestCount, testNum)
	// Keep the download speed progress bar the same length as the latency progress bar
	bar_a := len(strconv.Itoa(len(ipSet)))
	bar_b := "          "
	for i := 0; i < bar_a; i++ {
		bar_b += " "
	}
	bar := utils.NewBar(TestCount, bar_b, "")
	for i := 0; i < testNum; i++ {
		speed, colo := downloadHandler(ipSet[i].IP)
		ipSet[i].DownloadSpeed = speed
		if ipSet[i].Colo == "" { // Only populate Colo if empty; otherwise it was already fetched during HTTPing
			ipSet[i].Colo = colo
		}
		// Filter each IP against the lower download speed limit after testing
		if speed >= MinSpeed*1024*1024 {
			bar.Grow(1, "")
			speedSet = append(speedSet, ipSet[i]) // Add to result slice when speed meets the threshold
			if len(speedSet) == TestCount {       // Stop once enough qualifying IPs (-dn) are collected
				break
			}
		}
	}
	bar.Done()
	if MinSpeed == 0.00 { // Return all test data if no lower download speed limit is set
		speedSet = utils.DownloadSpeedSet(ipSet)
	} else if utils.Debug && len(speedSet) == 0 { // When -sl is set in debug mode and no IP meets the threshold, return all test data so the user can inspect results and adjust the threshold
		utils.Yellow.Println("[Debug] No IP met the minimum download speed threshold; ignoring the filter and returning all results (to help adjust thresholds next run).")
		speedSet = utils.DownloadSpeedSet(ipSet)
	}
	// Sort by speed
	sort.Sort(speedSet)
	return
}

func getDialContext(ip *net.IPAddr) func(ctx context.Context, network, address string) (net.Conn, error) {
	var fakeSourceAddr string
	if isIPv4(ip.String()) {
		fakeSourceAddr = fmt.Sprintf("%s:%d", ip.String(), TCPPort)
	} else {
		fakeSourceAddr = fmt.Sprintf("[%s]:%d", ip.String(), TCPPort)
	}
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, fakeSourceAddr)
	}
}

// Unified debug output for download request errors
func printDownloadDebugInfo(ip *net.IPAddr, err error, statusCode int, url, lastRedirectURL string, response *http.Response) {
	finalURL := url // Default final URL so it can still be logged when response is nil
	if lastRedirectURL != "" {
		finalURL = lastRedirectURL // Prefer the last redirect target when a redirect occurred
	} else if response != nil && response.Request != nil && response.Request.URL != nil {
		finalURL = response.Request.URL.String() // Otherwise use the last successful response URL
	}
	if url != finalURL { // URL mismatch indicates a redirect caused the error
		if statusCode > 0 { // Status code > 0 means an HTTP status code error
			utils.Red.Printf("[Debug] IP: %s, download test aborted, HTTP status code: %d, test URL: %s, failing redirect URL: %s\n", ip.String(), statusCode, url, finalURL)
		} else {
			utils.Red.Printf("[Debug] IP: %s, download test failed, error: %v, test URL: %s, failing redirect URL: %s\n", ip.String(), err, url, finalURL)
		}
	} else { // No redirect occurred
		if statusCode > 0 { // Status code > 0 means an HTTP status code error
			utils.Red.Printf("[Debug] IP: %s, download test aborted, HTTP status code: %d, test URL: %s\n", ip.String(), statusCode, url)
		} else {
			utils.Red.Printf("[Debug] IP: %s, download test failed, error: %v, test URL: %s\n", ip.String(), err, url)
		}
	}
}

// return download Speed
func downloadHandler(ip *net.IPAddr) (float64, string) {
	var lastRedirectURL string // Record the last redirect target for error logging
	client := &http.Client{
		Transport: &http.Transport{DialContext: getDialContext(ip)},
		Timeout:   Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			lastRedirectURL = req.URL.String() // Record each redirect target for error logging
			if len(via) > 10 {                 // Limit to a maximum of 10 redirects
				if utils.Debug { // Output extra info in debug mode
					utils.Red.Printf("[Debug] IP: %s, too many redirects during download test, aborting, test URL: %s\n", ip.String(), req.URL.String())
				}
				return http.ErrUseLastResponse
			}
			if req.Header.Get("Referer") == defaultURL { // Omit Referer on redirect when using the default download test URL
				req.Header.Del("Referer")
			}
			return nil
		},
	}
	defer client.CloseIdleConnections()
	req, err := http.NewRequest("GET", URL, nil)
	if err != nil {
		if utils.Debug { // Output extra info in debug mode
			utils.Red.Printf("[Debug] IP: %s, failed to create download test request, error: %v, test URL: %s\n", ip.String(), err, URL)
		}
		return 0.0, ""
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_12_6) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/98.0.4758.80 Safari/537.36")

	response, err := client.Do(req)
	if err != nil {
		if utils.Debug { // Output extra info in debug mode
			printDownloadDebugInfo(ip, err, 0, URL, lastRedirectURL, response)
		}
		return 0.0, ""
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		if utils.Debug { // Output extra info in debug mode
			printDownloadDebugInfo(ip, nil, response.StatusCode, URL, lastRedirectURL, response)
		}
		return 0.0, ""
	}

	// Extract region code from response headers
	colo := getHeaderColo(response.Header)

	timeStart := time.Now()           // Start time (now)
	timeEnd := timeStart.Add(Timeout) // End time after adding download test duration

	contentLength := response.ContentLength // File size
	buffer := make([]byte, bufferSize)

	var (
		contentRead     int64 = 0
		timeSlice             = Timeout / 100
		timeCounter           = 1
		lastContentRead int64 = 0
	)

	var nextTime = timeStart.Add(timeSlice * time.Duration(timeCounter))
	e := ewma.NewMovingAverage()

	// Loop calculation; exit when the file finishes downloading (equal lengths)
	for contentLength != contentRead {
		currentTime := time.Now()
		if currentTime.After(nextTime) {
			timeCounter++
			nextTime = timeStart.Add(timeSlice * time.Duration(timeCounter))
			e.Add(float64(contentRead - lastContentRead))
			lastContentRead = contentRead
		}
		// Exit if the download test duration has been exceeded
		if currentTime.After(timeEnd) {
			break
		}
		bufferRead, err := response.Body.Read(buffer)
		if err != nil {
			if err != io.EOF { // Exit on non-EOF download errors (e.g., timeout)
				break
			} else if contentLength == -1 { // Exit when download finishes with unknown content length, e.g., https://speed.cloudflare.com/__down?bytes=200000000; if it finishes within 10s, the measured speed may be artificially low or even 0.00 when very fast
				break
			}
			// Previous time slice
			last_time_slice := timeStart.Add(timeSlice * time.Duration(timeCounter-1))
			// Downloaded bytes / ((current time - previous time slice) / time slice)
			e.Add(float64(contentRead-lastContentRead) / (float64(currentTime.Sub(last_time_slice)) / float64(timeSlice)))
		}
		contentRead += int64(bufferRead)
	}
	return e.Value() / (Timeout.Seconds() / 120), colo
}
