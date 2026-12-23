package task

import (
	//"crypto/tls"

	"io"
	"log"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/XIU2/CloudflareSpeedTest/utils"
)

var (
	Httping               bool
	HttpingStatusCode     int
	HttpingCFColo         string
	HttpingCFColomap      *sync.Map
	RegexpColoIATACode    = regexp.MustCompile(`[A-Z]{3}`)  // Regex to match 3-letter IATA airport region codes
	RegexpColoCountryCode = regexp.MustCompile(`[A-Z]{2}`)  // Regex to match 2-letter country codes (e.g., US, CN, UK)
	RegexpColoGcore       = regexp.MustCompile(`^[a-z]{2}`) // Regex to match lowercase city codes (e.g., us, cn, uk)
)

// pingReceived pingTotalTime
func (p *Ping) httping(ip *net.IPAddr) (int, time.Duration, string) {
	hc := http.Client{
		Timeout: time.Second * 2,
		Transport: &http.Transport{
			DialContext: getDialContext(ip),
			//TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // Skip TLS certificate verification
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse // Prevent redirects
		},
	}
	defer hc.CloseIdleConnections()

	// Make an initial request to obtain the HTTP status code and region code
	var colo string
	{
		request, err := http.NewRequest(http.MethodHead, URL, nil)
		if err != nil {
			if utils.Debug { // Output extra info in debug mode
				utils.Red.Printf("[Debug] IP: %s, failed to create latency test request, error: %v, test URL: %s\n", ip.String(), err, URL)
			}
			return 0, 0, ""
		}
		request.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_12_6) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/98.0.4758.80 Safari/537.36")
		response, err := hc.Do(request)
		if err != nil {
			if utils.Debug { // Output extra info in debug mode
				utils.Red.Printf("[Debug] IP: %s, latency test failed, error: %v, test URL: %s\n", ip.String(), err, URL)
			}
			return 0, 0, ""
		}
		defer response.Body.Close()

		//fmt.Println("IP:", ip, "StatusCode:", response.StatusCode, response.Request.URL)
		// If no status code is specified or it is invalid, default to accepting 200, 301, and 302
		if HttpingStatusCode == 0 || HttpingStatusCode < 100 || HttpingStatusCode > 599 {
			if response.StatusCode != 200 && response.StatusCode != 301 && response.StatusCode != 302 {
				if utils.Debug { // Output extra info in debug mode
					utils.Red.Printf("[Debug] IP: %s, latency test aborted, HTTP status code: %d, test URL: %s\n", ip.String(), response.StatusCode, URL)
				}
				return 0, 0, ""
			}
		} else {
			if response.StatusCode != HttpingStatusCode {
				if utils.Debug { // Output extra info in debug mode
					utils.Red.Printf("[Debug] IP: %s, latency test aborted, HTTP status code: %d, expected HTTP status code: %d, test URL: %s\n", ip.String(), response.StatusCode, HttpingStatusCode, URL)
				}
				return 0, 0, ""
			}
		}

		io.Copy(io.Discard, response.Body)

		// Extract region code from response headers
		colo = getHeaderColo(response.Header)

		// Only filter by airport/region code when -cfcolo is specified
		if HttpingCFColo != "" {
			// Check whether the region code matches the requested list
			colo = p.filterColo(colo)
			if colo == "" { // Stop testing this IP if no region code matches
				if utils.Debug { // Output extra info in debug mode
					utils.Red.Printf("[Debug] IP: %s, region code mismatch: %s\n", ip.String(), colo)
				}
				return 0, 0, ""
			}
		}
	}

	// Run latency test loop
	success := 0
	var delay time.Duration
	for i := 0; i < PingTimes; i++ {
		request, err := http.NewRequest(http.MethodHead, URL, nil)
		if err != nil {
			log.Fatal("Unexpected error, please report: ", err)
			return 0, 0, ""
		}
		request.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_12_6) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/98.0.4758.80 Safari/537.36")
		if i == PingTimes-1 {
			request.Header.Set("Connection", "close")
		}
		startTime := time.Now()
		response, err := hc.Do(request)
		if err != nil {
			continue
		}
		success++
		io.Copy(io.Discard, response.Body)
		_ = response.Body.Close()
		duration := time.Since(startTime)
		delay += duration
	}

	return success, delay, colo
}

func MapColoMap() *sync.Map {
	if HttpingCFColo == "" {
		return nil
	}
	// Convert region codes from -cfcolo to uppercase and store them in a map
	colos := strings.Split(strings.ToUpper(HttpingCFColo), ",")
	colomap := &sync.Map{}
	for _, colo := range colos {
		colomap.Store(colo, colo)
	}
	return colomap
}

// Extract region code from response headers
func getHeaderColo(header http.Header) (colo string) {
	if header.Get("server") != "" {
		// Cloudflare CDN
		// server: cloudflare
		// cf-ray: 7bd32409eda7b020-SJC
		if header.Get("server") == "cloudflare" {
			if colo = header.Get("cf-ray"); colo != "" {
				return RegexpColoIATACode.FindString(colo)
			}
		}
		// CDN77 CDN (test URL: https://www.cdn77.com)
		// server: CDN77-Turbo
		// x-77-pop: losangelesUSCA // US POPs appear as USCA; currently only US is extracted
		// x-77-pop: frankfurtDE
		// x-77-pop: amsterdamNL
		// x-77-pop: singaporeSG
		if header.Get("server") == "CDN77-Turbo" {
			if colo = header.Get("x-77-pop"); colo != "" {
				return RegexpColoCountryCode.FindString(colo)
			}
		}
		// Bunny CDN (test URL: https://bunny.net)
		// server: BunnyCDN-TW1-1121
		if colo = header.Get("server"); strings.Contains(colo, "BunnyCDN-") {
			return RegexpColoCountryCode.FindString(strings.TrimPrefix(colo, "BunnyCDN-")) // Strip BunnyCDN- prefix before matching
		}
	}
	// AWS CloudFront CDN (test URL: https://d7uri8nf7uskq.cloudfront.net/tools/list-cloudfront-ips)
	// x-amz-cf-pop: SIN52-P1
	if colo = header.Get("x-amz-cf-pop"); colo != "" {
		return RegexpColoIATACode.FindString(colo)
	}
	// Fastly CDN (test URL: https://fastly.jsdelivr.net/gh/XIU2/CloudflareSpeedTest@master/go.mod)
	// x-served-by: cache-qpg1275-QPG
	// x-served-by: cache-fra-etou8220141-FRA, cache-hhr-khhr2060043-HHR (the last one is the actual edge location)
	if colo = header.Get("x-served-by"); colo != "" {
		if matches := RegexpColoIATACode.FindAllString(colo, -1); len(matches) > 0 {
			return matches[len(matches)-1] // Fastly's x-served-by may contain multiple codes; use the last one
		}
	}
	// Gcore CDN headers (note: city codes rather than country codes), test URL: https://assets.gcore.pro/assets/icons/shield-lock.svg
	// x-id-fe: fr5-hw-edge-gc17
	// x-shard: fr5-shard0-default
	// x-id: fr5-hw-edge-gc28
	if colo = header.Get("x-id-fe"); colo != "" {
		if colo = RegexpColoGcore.FindString(colo); colo != "" {
			return strings.ToUpper(colo) // Convert lowercase region code to uppercase
		}
	}

	// Return empty string if no supported CDN header was found
	return ""
}

// Filter region code
func (p *Ping) filterColo(colo string) string {
	if colo == "" {
		return ""
	}
	// Return directly if -cfcolo is not specified
	if HttpingCFColomap == nil {
		return colo
	}
	// Match region code against the specified set
	_, ok := HttpingCFColomap.Load(colo)
	if ok {
		return colo
	}
	return ""
}
