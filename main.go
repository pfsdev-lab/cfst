package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"time"

	"github.com/XIU2/CloudflareSpeedTest/task"
	"github.com/XIU2/CloudflareSpeedTest/utils"
)

var (
	version, versionNew string
)

func init() {
	var printVersion bool
	var help = `
CloudflareSpeedTest ` + version + `
Test the latency and speed of all IPs for various CDNs or websites to find the fastest IP (IPv4+IPv6)!
https://github.com/XIU2/CloudflareSpeedTest

Flags:
    -n 200
        Latency test threads; more threads make latency testing faster, avoid setting too high on weak devices (e.g., routers); (default 200, max 1000)
    -t 4
        Latency test count; number of latency tests per IP; (default 4)
    -dn 10
        Download test count; number of lowest-latency IPs to download-test after sorting; (default 10)
    -dt 10
        Download test duration; max download test time per IP, do not set too short; (default 10s)
    -tp 443
        Test port; port used for latency/download testing; (default 443)
    -url https://cf.xiu2.xyz/url
        Test URL; URL used for latency (HTTPing) and download testing; default URL availability is not guaranteed, self-hosting is recommended

    -httping
        Switch latency test mode to HTTP protocol using the [-url] parameter; (default TCPing)
    -httping-code 200
        Valid HTTP status code for HTTPing latency tests, single code only; (default 200 301 302)
    -cfcolo HKG,KHH,NRT,LAX,SEA,SJC,FRA,MAD
        Filter by region; IATA airport codes or country/city codes, comma-separated, HTTPing mode only; (default all regions)

    -tl 200
        Upper average latency limit; only output IPs below this latency, can be combined with other limits; (default 9999 ms)
    -tll 40
        Lower average latency limit; only output IPs above this latency; (default 0 ms)
    -tlr 0.2
        Upper packet loss rate limit; only output IPs at or below this rate (0.00~1.00), 0 filters out any packet loss; (default 1.00)
    -sl 5
        Lower download speed limit; only output IPs above this speed, keeps testing until [-dn] IPs are found; (default 0.00 MB/s)

    -p 10
        Number of results to print; directly display this many results after testing, 0 exits without printing; (default 10)
    -f ip.txt
        IP range data file; quote paths containing spaces; supports other CDN IP ranges; (default ip.txt)
    -ip 1.1.1.1,2.2.2.2/24,2606:4700::/32
        Specify IP ranges directly via flag, comma-separated; (default empty)
    -o result.csv
        Output result file; quote paths containing spaces; set empty [-o ""] to disable file output; (default result.csv)

    -dd
        Disable download speed test; results are sorted by latency when disabled (default sorts by download speed); (default enabled)
    -allip
        Test all IPs; test every IP in the IP ranges (IPv4 only); (default randomly tests one IP per /24 subnet)

    -debug
        Debug output mode; prints more logs in unexpected situations for troubleshooting; (default off)

    -v
        Print version + check for updates
    -h
        Print help message
`
	var minDelay, maxDelay, downloadTime int
	var maxLossRate float64
	flag.IntVar(&task.Routines, "n", 200, "Latency test threads")
	flag.IntVar(&task.PingTimes, "t", 4, "Latency test count")
	flag.IntVar(&task.TestCount, "dn", 10, "Download test count")
	flag.IntVar(&downloadTime, "dt", 10, "Download test duration")
	flag.IntVar(&task.TCPPort, "tp", 443, "Test port")
	flag.StringVar(&task.URL, "url", "https://cf.xiu2.xyz/url", "Test URL")

	flag.BoolVar(&task.Httping, "httping", false, "Switch to HTTPing mode")
	flag.IntVar(&task.HttpingStatusCode, "httping-code", 0, "Valid HTTP status code")
	flag.StringVar(&task.HttpingCFColo, "cfcolo", "", "Filter by region code")

	flag.IntVar(&maxDelay, "tl", 9999, "Upper average latency limit")
	flag.IntVar(&minDelay, "tll", 0, "Lower average latency limit")
	flag.Float64Var(&maxLossRate, "tlr", 1, "Upper packet loss rate limit")
	flag.Float64Var(&task.MinSpeed, "sl", 0, "Lower download speed limit")

	flag.IntVar(&utils.PrintNum, "p", 10, "Number of results to print")
	flag.StringVar(&task.IPFile, "f", "ip.txt", "IP range data file")
	flag.StringVar(&task.IPText, "ip", "", "Specify IP range data")
	flag.StringVar(&utils.Output, "o", "result.csv", "Output result file")

	flag.BoolVar(&task.Disable, "dd", false, "Disable download speed test")
	flag.BoolVar(&task.TestAll, "allip", false, "Test all IPs")

	flag.BoolVar(&utils.Debug, "debug", false, "Debug output mode")

	flag.BoolVar(&printVersion, "v", false, "Print program version")
	flag.Usage = func() { fmt.Print(help) }
	flag.Parse()

	if task.MinSpeed > 0 && time.Duration(maxDelay)*time.Millisecond == utils.InputMaxDelay {
		utils.Yellow.Println("[Tip] When using [-sl], it is recommended to pair it with [-tl] to avoid testing indefinitely when [-dn] IPs cannot be found...")
	}
	utils.InputMaxDelay = time.Duration(maxDelay) * time.Millisecond
	utils.InputMinDelay = time.Duration(minDelay) * time.Millisecond
	utils.InputMaxLossRate = float32(maxLossRate)
	task.Timeout = time.Duration(downloadTime) * time.Second
	task.HttpingCFColomap = task.MapColoMap()

	if printVersion {
		println(version)
		fmt.Println("Checking for updates...")
		checkUpdate()
		if versionNew != "" {
			utils.Yellow.Printf("*** New version [%s] available! Please visit [https://github.com/XIU2/CloudflareSpeedTest] to update! ***", versionNew)
		} else {
			utils.Green.Println("Currently on the latest version [" + version + "]!")
		}
		os.Exit(0)
	}
}

func main() {
	task.InitRandSeed() // Seed the random number generator

	fmt.Printf("# XIU2/CloudflareSpeedTest %s \n\n", version)

	// Start latency test + filter by delay/loss rate
	pingData := task.NewPing().Run().FilterDelay().FilterLossRate()
	// Start download speed test
	speedData := task.TestDownloadSpeed(pingData)
	utils.ExportCsv(speedData) // Export results to file
	speedData.Print()          // Print results
	endPrint()                 // Handle exit behavior (for Windows)
}

// Handle exit behavior (for Windows)
func endPrint() {
	if utils.NoPrintResult() { // If printing results is disabled, exit immediately
		return
	}
	if runtime.GOOS == "windows" { // On Windows, wait for Enter or Ctrl+C to avoid closing immediately when double-clicked
		fmt.Printf("Press Enter or Ctrl+C to exit.")
		fmt.Scanln()
	}
}

// Check for updates
func checkUpdate() {
	timeout := 10 * time.Second
	client := http.Client{Timeout: timeout}
	res, err := client.Get("https://api.xiu2.xyz/ver/cloudflarespeedtest.txt")
	if err != nil {
		return
	}
	// Read response body: []byte
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return
	}
	// Close response body stream
	defer res.Body.Close()
	if string(body) != version {
		versionNew = string(body)
	}
}
