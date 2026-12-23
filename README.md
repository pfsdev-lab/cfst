# XIU2/CloudflareSpeedTest

[![Go Version](https://img.shields.io/github/go-mod/go-version/XIU2/CloudflareSpeedTest.svg?style=flat-square&label=Go&color=00ADD8&logo=go)](https://github.com/XIU2/CloudflareSpeedTest/)
[![Release Version](https://img.shields.io/github/v/release/XIU2/CloudflareSpeedTest.svg?style=flat-square&label=Release&color=00ADD8&logo=github)](https://github.com/XIU2/CloudflareSpeedTest/releases/latest)
[![GitHub license](https://img.shields.io/github/license/XIU2/CloudflareSpeedTest.svg?style=flat-square&label=License&color=00ADD8&logo=github)](https://github.com/XIU2/CloudflareSpeedTest/)
[![GitHub Star](https://img.shields.io/github/stars/XIU2/CloudflareSpeedTest.svg?style=flat-square&label=Star&color=00ADD8&logo=github)](https://github.com/XIU2/CloudflareSpeedTest/)
[![GitHub Fork](https://img.shields.io/github/forks/XIU2/CloudflareSpeedTest.svg?style=flat-square&label=Fork&color=00ADD8&logo=github)](https://github.com/XIU2/CloudflareSpeedTest/)

Many overseas websites use Cloudflare CDN, yet the IPs assigned to visitors in mainland China are often suboptimal (high latency, packet loss, and slow speeds).  
Although Cloudflare publishes all of its [IP ranges](https://www.cloudflare.com/ips/), finding the best one manually out of so many IPs is exhausting — which is why this tool exists.

**"Self-selected optimal IP": Test Cloudflare CDN latency and speed to find the fastest IP (IPv4+IPv6)!** If you find it useful, **leave a `⭐` to show support~**

> _Check out my other open-source projects: [**TrackersList.com** - Popular BT Tracker list to boost BitTorrent download speeds~](https://github.com/XIU2/TrackersListCollection) <img src="https://img.shields.io/github/stars/XIU2/TrackersListCollection.svg?style=flat-square&label=Star&color=4285dd&logo=github" height="16px" />_  
> _[**UserScript** - 🐵 Over a dozen **Tampermonkey scripts**, including GitHub high-speed downloads, Zhihu enhancements, seamless auto-paging, eye-care mode, and more~](https://github.com/XIU2/UserScript) <img src="https://img.shields.io/github/stars/XIU2/UserScript.svg?style=flat-square&label=Star&color=4285dd&logo=github" height="16px" />_  
> _[**SNIProxy** - 🧷 A simple SNI Proxy for personal use (cross-platform, upstream proxy support, easy configuration, etc.)~](https://github.com/XIU2/SNIProxy) <img src="https://img.shields.io/github/stars/XIU2/SNIProxy.svg?style=flat-square&label=Star&color=4285dd&logo=github" height="16px" />_  

Of course, this project also supports latency testing for **`other CDNs / websites with multiple resolved IPs`**, though you will need to provide your own download speed test URL.

> [!IMPORTANT]
> Cloudflare CDN has **explicitly prohibited proxy usage** in its terms. Using **proxies over CDN** is at your own risk — do not over-rely on it. See [#382](https://github.com/XIU2/CloudflareSpeedTest/discussions/382) [#383](https://github.com/XIU2/CloudflareSpeedTest/discussions/383).

****
## \# Quick Start

### Download and Run

1. Download the precompiled binary ([GitHub Releases](https://github.com/XIU2/CloudflareSpeedTest/releases) / [Lanzou Cloud](https://xiu.lanzoub.com/b0742hkxe)) and extract it.
2. Double-click `cfst.exe` (on Windows) and wait for the speed test to finish...

<details>
<summary><code><strong>「 Click to view other installation methods on Windows 」</strong></code></summary>

****

If you have Scoop (a command-line installer for Windows), you can install it like this:

```sh
# Add the popular community bucket: dorado
scoop bucket add dorado https://github.com/chawyehsu/dorado
# Install cloudflare-speedtest
scoop install dorado/cloudflare-speedtest
```

</details>

<details>
<summary><code><strong>「 Click to view usage examples on Linux / macOS 」</strong></code></summary>

****

The commands below are examples only — please check [**Releases**](https://github.com/XIU2/CloudflareSpeedTest/releases) for actual version numbers and filenames.

> Installation and usage on macOS are the same, though you can download and extract the archive however you prefer (skipping the first few steps below). You still need to run it in a terminal (and don't forget to **grant execute permissions**).

```yaml
# For first-time setup, create a new directory (skip this step when updating)
mkdir cfst

# Enter the directory (when updating, start here and repeat the download & extract steps)
cd cfst

# Download the CFST archive (this URL always points to the latest release; replace the filename as needed)
wget -N https://github.com/XIU2/CloudflareSpeedTest/releases/latest/download/cfst_linux_amd64.tar.gz
# If downloading from a restricted network in China, try one of these mirrors:
# wget -N https://wget.la/https://github.com/XIU2/CloudflareSpeedTest/releases/latest/download/cfst_linux_amd64.tar.gz
# wget -N https://ghfast.top/https://github.com/XIU2/CloudflareSpeedTest/releases/latest/download/cfst_linux_amd64.tar.gz
# wget -N https://ghproxy.it/https://github.com/XIU2/CloudflareSpeedTest/releases/latest/download/cfst_linux_amd64.tar.gz
# wget -N https://gh-proxy.org/https://github.com/XIU2/CloudflareSpeedTest/releases/latest/download/cfst_linux_amd64.tar.gz
# wget -N https://cdn.gh-proxy.org/https://github.com/XIU2/CloudflareSpeedTest/releases/latest/download/cfst_linux_amd64.tar.gz
# If the download fails, try removing -N (remember to remove the old archive first when updating: rm cfst_linux_amd64.tar.gz)
# To download a specific version, e.g.: wget -N https://github.com/XIU2/CloudflareSpeedTest/releases/download/v2.3.4/cfst_linux_amd64.tar.gz

# Extract (overwrites existing files directly; replace filename as needed)
tar -zxf cfst_linux_amd64.tar.gz

# Grant execute permission
chmod +x cfst

# Run (without flags)
./cfst

# Run (with example flags)
./cfst -tl 200 -dn 20
```

> If the **average latency is extremely low** (e.g., 0.xx ms), CFST is **routing through a proxy**. Please disable your proxy software before testing.  
> If running on a **router**, disable the router's proxy (or exclude CFST), otherwise results may be **inaccurate/unusable**.

</details>

****

> _Simple tutorials for running CFST on a **phone**: **[Android](https://github.com/XIU2/CloudflareSpeedTest/discussions/61), [Android App](https://github.com/Hsia97/CFSTAPP), [Android App](https://github.com/xianshenglu/cloudflare-ip-tester-app), [iOS](https://github.com/XIU2/CloudflareSpeedTest/discussions/321)**_

> [!NOTE]
> Note: This tool is designed for websites only and **does not support selecting optimal IPs for Cloudflare WARP (UDP protocol)**. See [#392](https://github.com/XIU2/CloudflareSpeedTest/discussions/392).

### Sample Output

After the test finishes, the **fastest 10 IPs** are displayed by default (illustrative output only):

```bash
IP Address        Sent    Recv    Loss    Avg(ms)   Speed(MB/s)     Colo
104.27.200.69     4       4       0.00    146.23    28.64           LAX
172.67.60.78      4       4       0.00    139.82    15.02           SEA
104.25.140.153    4       4       0.00    146.49    14.90           SJC
104.27.192.65     4       4       0.00    140.28    14.07           LAX
172.67.62.214     4       4       0.00    139.29    12.71           LAX
104.27.207.5      4       4       0.00    145.92    11.95           LAX
172.67.54.193     4       4       0.00    146.71    11.55           LAX
104.22.66.8       4       4       0.00    147.42    11.11           SEA
104.27.197.63     4       4       0.00    131.29    10.26           FRA
172.67.58.91      4       4       0.00    140.19    9.14            SJC
...

# If average latency is very low (e.g., 0.xx), CFST went through a proxy. Disable your proxy before testing.
# If running on a router, disable the router's proxy (or exclude CFST), otherwise results may be inaccurate/unusable.

# Because each run picks random IPs from every IP range, results will differ each time — this is normal!

# Note: The very first test after booting a PC often shows noticeably higher latency (even with manual TCPing), while subsequent runs are normal.
# Consider running a quick throwaway test first after boot (you can close it once the progress bar starts moving).

# High-level steps under default flags:
# 1. Latency test (TCPing by default; pass -httping for HTTPing mode)
# 2. Sort & filter by latency (grouped by packet loss rate, so low-latency IPs with packet loss may appear further down)
# 3. Download speed test (starts from lowest-latency IPs; stops after 10 by default)
# 4. Sort by download speed (highest to lowest)
# 5. Output results (control console printing with -p 0 and file output with -o "")
```

The first row of the result is the **fastest IP with the lowest average latency and highest download speed**!

Full results are saved to `result.csv` in the current directory and can be opened with a **text editor or spreadsheet app**:

```
IP Address,Sent,Received,Loss Rate,Avg Delay,Download Speed (MB/s),Colo
104.27.200.69,4,4,0.00,146.23,28.64,LAX
```

> [!NOTE]
> _If you see **download speed of 0.00**, use **debug mode `-debug`** to troubleshoot. See: [**# All download speed tests show 0.00?**](#all-download-speed-tests-show-000)_

> _You can **further filter the full results** as needed, or check Advanced Usage to **specify filter conditions**!_

****
## \# Advanced Usage

Running with no flags uses default settings. To **find the best IP more efficiently**, combine the available flags:

```text
C:\>cfst -h

CloudflareSpeedTest vX.X.X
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
        Test URL; URL used for latency (HTTPing) and download testing; default URL availability is not guaranteed, self-hosting is recommended.
        During download tests, CFST extracts the region code from HTTP response headers (supports Cloudflare, AWS CloudFront, Fastly, Gcore, CDN77, Bunny, etc.).

    -httping
        Switch latency test mode to HTTP protocol using the [-url] parameter; (default TCPing)
        In HTTPing mode, CFST extracts the region code from HTTP response headers (supports Cloudflare, AWS CloudFront, Fastly, Gcore, CDN77, Bunny, etc.).
        Note: HTTPing is essentially a form of network scanning. Lower concurrency (-n) when running on a VPS/server to avoid suspension by strict providers.
        If available IP counts look normal on the first HTTPing run but drop toward 0 on subsequent runs before recovering later, your ISP or Cloudflare CDN may be temporarily rate-limiting scanning activity. Lower -n to reduce this.
    -httping-code 200
        Valid HTTP status code for HTTPing latency tests, single code only; (default 200 301 302)
    -cfcolo HKG,KHH,NRT,LAX,SEA,SJC,FRA,MAD
        Filter by region; IATA airport codes or country/city codes, comma-separated, case-insensitive, HTTPing mode only; (default all regions)
        Supports Cloudflare, AWS CloudFront, Fastly, Gcore, CDN77, Bunny, etc.
        Cloudflare, AWS CloudFront, and Fastly use 3-letter IATA airport codes, e.g.: HKG,LAX
        CDN77 and Bunny use 2-letter country/region codes, e.g.: US,CN
        Gcore uses 2-letter city codes, e.g.: FR,AM
        Be sure to supply the code type appropriate for the CDN you are testing.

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
        Note: In some shells (e.g., PowerShell), -o "" may be dropped and cause an error; use a space -o " " instead.

    -dd
        Disable download speed test; results are sorted by latency when disabled (default sorts by download speed); (default enabled)
    -allip
        Test all IPs; test every IP in the IP ranges (IPv4 only); (default randomly tests one IP per /24 subnet)

    -debug
        Debug output mode; prints more logs in unexpected situations for troubleshooting; (default off)
        Currently covers HTTPing latency tests and download speed tests, printing the error reason whenever an IP test is aborted.
        For example: HTTP status mismatch, bad test URL, timeout during HTTPing; or blocked URL, HTTP 403, timeout during download testing (causing 0.00 results).

    -v
        Print version + check for updates
    -h
        Print help message
```

### Understanding the Output

To avoid confusion about the **output during testing (Available count, queue size, why a download test "stopped" early, or why the progress bar seems "stuck")**, here is a quick explanation.

<details>
<summary><code><strong>「 Click to expand 」</strong></code></summary>

****

> This example uses common flags together: `-tll 40 -tl 150 -sl 1 -dn 5`, producing:

```text
# XIU2/CloudflareSpeedTest vX.X.X

Starting latency test (mode: TCP, port: 443, range: 40 ~ 150 ms, loss: 1.00)
321 / 321 [-----------------------------------------------------------] Available: 30
Starting download speed test (min speed: 1.00 MB/s, count: 5, queue: 10)
3 / 5 [-----------------------------------------↗--------------------]
IP Address        Sent    Recv    Loss    Avg(ms)   Speed(MB/s)     Colo
XXX.XXX.XXX.XXX   4       4       0.00    83.32     3.66            LAX
XXX.XXX.XXX.XXX   4       4       0.00    107.81    2.49            LAX
XXX.XXX.XXX.XXX   4       3       0.25    149.59    1.04            N/A

Full speed test results have been written to result.csv. You can view it with a text editor or spreadsheet app.
Press Enter or Ctrl+C to exit.
```

****

> New users sometimes wonder: **30 IPs were available after latency testing — why did only 3 remain at the end?**  
> And what does `queue` mean in the download speed test?

During the latency test, the right side of the progress bar shows the real-time available IP count (`Available: 30`). This counts **IPs that responded without timing out**, independent of latency or packet-loss filters. Once latency testing finishes, CFST applies the **latency bounds and packet-loss filter**, leaving only `10` IPs (`queue: 10` waiting for download speed testing).

In the example above, out of `321` IPs tested for latency, `30` responded without timing out; after filtering for `40 ~ 150 ms` and the loss-rate limit, `10` IPs remained. If you disabled download testing with `-dd`, those `10` IPs would be printed directly. Here, download testing is enabled, so all `10` proceed into the download test (`queue: 10`).

> Because download speed tests run sequentially one IP at a time, the number of IPs waiting to be tested is called the `queue`.

****

> You may also notice: **I asked for 5 IPs meeting the download speed threshold — why did it "stop" at 3?**

In the download progress bar `3 / 5`, `3` is the number of IPs found that meet the minimum download speed (above `1 MB/s`), and `5` is the target count (`-dn 5`).

> Note: If `-dn` is larger than the queue (for instance, only `4` IPs passed latency filtering), the denominator automatically drops to match the queue size (`4`), rather than `5`.

After testing all `10` IPs in the queue, only `3` exceeded `1 MB/s` — the other `7` fell short.

So it didn't "abort before reaching 5"; it simply finished testing the entire queue and only `3` qualified.

****

Another common case: when there are hundreds or thousands of available IPs and you set a download speed threshold, **why does the download progress bar stay stuck at `X / 5`?**

It isn't actually frozen — the bar only increments when an IP meets the speed threshold. Until enough qualifying IPs are found (or the queue finishes), CFST keeps testing. A seemingly stuck bar is a hint that your `-sl` threshold may be higher than what your network can realistically achieve, so you should lower it.

****

To avoid waiting through the entire queue when few IPs qualify, **lower or remove `-sl`**.

Whenever `-sl` is set, CFST keeps testing until it collects `-dn` qualifying IPs (default 10) or exhausts the queue. Removing `-sl` and using `-dn 20` tests only the 20 lowest-latency IPs and stops right away, saving time.

****

If the entire queue finishes with zero qualifying IPs, add `-debug` so CFST **ignores the filter and returns all test results**. That lets you see the actual download speeds and **lower `-sl` accordingly**.

> Note: If you **do not specify** `-sl`, CFST **always outputs all test results**.

Similarly, comparing `Available: 30` and `queue: 10` tells you whether your latency/loss filters are too strict. If many IPs are available but only 2 or 3 pass filtering, **relax your latency/packet-loss limits**.

Together, these two numbers help you calibrate both your **latency/loss** and **download speed** filters.

</details>

****

### Usage Examples

On Windows, passing flags requires running via CMD/PowerShell or adding flags to a shortcut target.

> [!TIP]
> - All flags have **default values** and can be omitted if the default works; flag **order does not matter**.  
> - In Windows **PowerShell**, replace `cfst` with `.\cfst`.  
> - On Linux / macOS, replace `cfst` with `./cfst`.

****

#### \# Running with Flags in CMD

A quick guide if you are unfamiliar with command-line flags.

<details>
<summary><code><strong>「 Click to expand 」</strong></code></summary>

****

Running CFST from CMD by its **absolute path** often fails because the default `-f ip.txt` is a relative path. It is easier to enter the CFST directory first and run it with relative paths:

**Method 1:**
1. Open the folder containing CFST.
2. Hold <kbd>Shift + Right-click</kbd> on an empty area.
3. Choose **Open command window here** (or Terminal/PowerShell).
4. Run with flags, e.g., `cfst -tl 200 -dn 20`.

**Method 2:**
1. Open the folder containing CFST.
2. Click the File Explorer address bar, type `cmd`, and press Enter.
3. Run with flags, e.g., `cfst -tl 200 -dn 20`.

> Or open any CMD window and run e.g. `cd /d "D:\Program Files\cfst"`.

> **Tip:** In **PowerShell**, replace `cfst` with `.\cfst`.  
> **Note:** In **PowerShell**, `-o ""` may be ignored as an empty argument and cause an error; use `-o " "` (with a space) instead.

</details>

****

#### \# Running with Flags via Windows Shortcut

If you rarely change your flags and prefer double-clicking, use a shortcut.

<details>
<summary><code><strong>「 Click to expand 」</strong></code></summary>

****

Right-click `cfst.exe` -> **Create shortcut**, then right-click the shortcut -> **Properties**, and edit the **Target**:

```bash
# To disable file output, add -o " " (note the space inside the quotes).
D:\ABC\cfst\cfst.exe -tl 200 -dn 20 -o " "

# If the path is quoted, place flags outside the quotes with a space before `-`.
"D:\Program Files\cfst\cfst.exe" -tl 200 -dn 20 -o " "

# Note: "Start in" on the shortcut must not be empty, otherwise ip.txt cannot be found.
```

</details>

****

#### \# IPv4/IPv6

<details>
<summary><code><strong>「 Click to expand 」</strong></code></summary>

****
```bash
# Test bundled IPv4 ranges (-f defaults to ip.txt and can be omitted)
cfst -f ip.txt

# Test bundled IPv6 ranges
# Since v2.1.0, mixed IPv4+IPv6 testing is supported and -ipv6 was removed; a single file can contain both.
cfst -f ipv6.txt

# Or pass IPs/CIDRs directly via flag
cfst -ip 1.1.1.1,2606:4700::/32
```

> When testing IPv6, you may notice the number of tested IPs varies each run — see [#120](https://github.com/XIU2/CloudflareSpeedTest/issues/120).  
> Because IPv6 space is enormous and most prefixes are unused, `ipv6.txt` only contains a scanned subset of active prefixes. Feel free to customize it; ASN source: [bgp.he.net](https://bgp.he.net/AS13335#_prefixes6).

</details>

****

#### \# HTTPing

<details>
<summary><code><strong>「 Click to expand 」</strong></code></summary>

****

There are two latency test modes: **TCP** and **HTTP**.  
TCP is faster and uses fewer resources with a 1-second timeout (default mode).  
HTTP is useful for verifying whether a domain is actually reachable via a given IP, with a 2-second timeout.  
For the same IP, latency typically follows **ICMP < TCP < HTTP**, with HTTP being most sensitive to packet loss and jitter.

> Note: HTTPing is essentially a form of **network scanning**. **Lower concurrency** (`-n`) when running on a server to avoid suspension by strict providers. If available IP counts drop to 0 after repeated runs and later recover, your ISP or Cloudflare CDN may have temporarily rate-limited you — **lower `-n`** to mitigate this.

> HTTPing only fetches **response headers**, not the response body (so file size does not affect HTTPing, though download speed tests still require a large file). This is similar to `curl -I`.

> In HTTPing mode, CFST extracts the region code from HTTP response headers (supports Cloudflare, AWS CloudFront, Fastly, Gcore, CDN77, Bunny, etc.). TCPing cannot retrieve region codes during latency testing, though download tests still extract them over HTTP.

```bash
# Add -httping to switch latency testing to HTTP mode
cfst -httping

# By default, HTTP status codes 200, 301, and 302 are considered valid.
# You can specify a single custom expected status code:
cfst -httping -httping-code 200

# Specify the HTTPing URL with -url (can be any webpage URL, not just a large file)
cfst -httping -url https://cf.xiu2.xyz/url
# When testing another website/CDN, provide a URL hosted on that website/CDN (the default URL only works for Cloudflare IPs).

# Note: If the test URL uses HTTP, pass -tp 80 (this sets the port for both latency and download tests).
# Ensure an http:// URL does not force-redirect to HTTPS; for non-80/443 ports, make sure the URL supports that port.
cfst -httping -tp 80 -url http://cdn.cloudflare.steamstatic.com/steam/apps/5952/movie_max.webm
```

</details>

****

#### \# Filtering by Region

<details>
<summary><code><strong>「 Click to expand 」</strong></code></summary>

****

Cloudflare CDN edge IPs are Anycast IPs — the physical server and region mapped to each IP are dynamic and vary by **location, ISP, and time of day** (for example, the same IP may route a US visitor to a US edge and a Japanese visitor to a Japanese edge; mainland China visitors are routed internationally depending on prefix routing).

> **Note:** Having many Asian Cloudflare POPs **does not mean you will be routed to them**. A user in Singapore may get plenty of Singapore edges, while someone elsewhere may see none after scanning everything — routing is controlled by the CDN and changes with congestion and cost. **Keep expectations realistic~**

If you pick any Cloudflare IP (e.g., `104.16.123.96`) and test it on a global [online ping tool](https://ping.sx/ping?t=104.16.123.96), you will see single-digit (often 0.x ms) latency across most of the world, jumping to 100+ ms in mainland China.

That is Anycast in action — and it is why online IP geolocation databases cannot reliably tell you which physical edge server you actually hit.

Besides reading **HTTP response headers** (how this feature works), you can visit `http://CloudflareIP/cdn-cgi/trace` manually to see which POP serves you.

> Supports **Cloudflare, AWS CloudFront, Fastly, Gcore, CDN77, Bunny**, etc.  
> Note that not all CDNs use Anycast; many restrict which IPs a site can use.

> **Cloudflare, AWS CloudFront, and Fastly** use **`3-letter IATA airport codes`**, e.g. `HKG,LAX`.  
> **CDN77 and Bunny** use **`2-letter country/region codes`**, e.g. `US,CN`.  
> **Gcore** uses **`2-letter city codes`**, e.g. `FR,AM`.  
> Use the code format matching the CDN you are testing with `-cfcolo`.

> **Note:** When filtering AWS CloudFront regions, pass a CloudFront URL via `-url` (the default URL is on Cloudflare). Some CloudFront URLs return HTTP 403 on HEAD requests; pass `-httping-code 403` in that case to read the region code properly.

```bash
# After latency testing, only IPs from the specified regions remain (and proceed to download testing unless -dd is set).
# If 0 results remain, no responding IP matched the requested regions.
# Separate multiple codes with commas; case-insensitive since v2.2.3.

cfst -httping -cfcolo HKG,KHH,NRT,LAX,SEA,SJC,FRA,MAD

# Note: -cfcolo only works in HTTPing mode (region codes are read from HTTP response headers).
# Download tests also read region codes from HTTP headers regardless of latency test mode.
```

> **`3-letter IATA airport codes`**: https://www.cloudflarestatus.com/  
> **`2-letter country codes`**: [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2#Officially_assigned_code_elements)

</details>

****

#### \# Relative and Absolute File Paths

<details>
<summary><code><strong>「 Click to expand 」</strong></code></summary>

****

```bash
# Specify IPv4 file, skip console output (-p 0), write to file
cfst -f 1.txt -p 0 -dd

# Specify IPv4 file, skip writing to file (-o ""), print top 10 to console
cfst -f 2.txt -o "" -p 10 -dd

# Relative paths in current directory (quote paths with spaces)
cfst -f 3.txt -o result.txt -dd


# Relative paths in an `abc` subdirectory (quote paths with spaces)
# Linux
./cfst -f abc/3.txt -o abc/result.txt -dd

# Windows (note backslashes)
cfst -f abc\3.txt -o abc\result.txt -dd


# Absolute paths for input and output files
# Linux
./cfst -f /abc/4.txt -o /abc/result.csv -dd

# Windows (note backslashes)
cfst -f C:\abc\4.txt -o C:\abc\result.csv -dd


# When launching CFST by its absolute path, -f and -o must also use absolute paths!
# Linux
/abc/cfst -f /abc/4.txt -o /abc/result.csv -dd

# Windows (note backslashes)
C:\abc\cfst -f C:\abc\4.txt -o C:\abc\result.csv -dd
```
</details>

****

#### \# Testing Other Ports

<details>
<summary><code><strong>「 Click to expand 」</strong></code></summary>

****

```bash
# Use -tp to specify a port other than default 443 (applies to both latency and download tests)

# When testing port 80 with download speed enabled, specify an http:// URL that does NOT redirect to HTTPS:
cfst -tp 80 -url http://speed.cloudflare.com/__down?bytes=99999999

# For ports other than 80/443, confirm your test URL supports that port.
```

</details>

****

#### \# Custom Test URL

<details>
<summary><code><strong>「 Click to expand 」</strong></code></summary>

****

```bash
# Applies to download speed tests and HTTPing latency tests (HTTPing accepts any webpage URL)

# Download URL requirements: direct download, file size > 200 MB, hosted on Cloudflare CDN
cfst -url https://cf.xiu2.xyz/url

# Note: For HTTP URLs (must not force-redirect to HTTPS), add -tp 80.
# For non-80/443 ports, confirm the URL supports that port.
cfst -tp 80 -url http://speed.cloudflare.com/__down?bytes=99999999
```

</details>

****

#### \# Custom Test Conditions (Target Latency / Packet Loss / Speed)

<details>
<summary><code><strong>「 Click to expand 」</strong></code></summary>

****

> Note: The **Available** count on the latency progress bar only counts **IPs that did not time out**, regardless of latency bounds.

- **[Upper average latency limit]** only:

```bash
# Max avg latency: 200 ms, min download speed: 0 MB/s
# Finds IPs below 200 ms, then download-tests the lowest 10
cfst -tl 200
```

> If **no IP meets the latency condition**, nothing is output.

****

- **[Upper average latency limit]** with **latency test only (no download test)**:

```bash
# Output all IPs below 200 ms without running download tests (-dn has no effect with -dd)
cfst -tl 200 -dd
```

****

- **[Lower + Upper average latency limits]**:

```bash
# Find IPs with avg latency between 60 ms and 200 ms, then download-test the lowest 10
cfst -tll 60 -tl 200
```

> Why ever discard lower-latency IPs?  
> - Some users simply want a specific latency range.  
> - **Lowest latency/loss doesn't always mean highest speed.** While low latency with zero loss generally indicates better quality, throughput can be throttled (e.g., QoS), so a slightly higher-latency IP may actually download faster.  
> - For example, China Mobile users often see low-latency Hong Kong IPs with poor or erratic speeds; `-tll` lets you skip them in favor of other regions (alternatively, use `-cfcolo` in HTTPing mode).

****

- **[Upper packet loss rate limit]** only:

```bash
# Max packet loss rate: 0.25 (range 0.00~1.00; 0 filters out any packet loss)
cfst -tlr 0.25
```

****

- **[Lower download speed limit]** only:

```bash
# Max avg latency: 9999 ms, min download speed: 5 MB/s, count: 10 (optional)
# Keeps testing until 10 IPs faster than 5 MB/s are found
cfst -sl 5 -dn 10
```

> If **no IP meets the speed threshold**, nothing is output. Run with `-debug` to **ignore the threshold and print all tested speeds**, then lower `-sl` accordingly.  
> Without `-sl`, CFST **always outputs all test results**.

> Without an upper latency limit, testing continues until enough IPs qualify or the queue runs out.  
> It is recommended to **pair `-sl` with `-tl`** so testing stops once the latency ceiling is reached.

****

- **[Upper average latency limit] + [Lower download speed limit]**:

```bash
# Both limits support decimals (e.g., -sl 0.5)
# Stops once 10 IPs with avg latency < 200 ms AND speed >= 5.6 MB/s are found
cfst -tl 200 -sl 5.6 -dn 10
```

> If **no IP meets the latency filter**, nothing is output.  
> If **no IP meets the speed filter**, nothing is output unless `-debug` is enabled (which prints all results to help tune your filters).  
> Run once without filters first to see realistic latency and speed ranges!

> Cloudflare's published ranges contain both **origin IPs and Anycast IPs**; origin IPs show `0.00` speed.  
> Add `-sl 0.01` to filter out origin IPs below `0.01 MB/s`.

****

Summary of output behavior for every filter combination:

**No latency or speed filters set (all defaults):**
- Always outputs **all test results**.

****

**Latency filter set (`-tl` / `-tll`, same with or without `-debug`):**
- If at least 1 IP qualifies: outputs **only the qualifying IPs** (and proceeds to download testing unless `-dd` is set).
- If 0 IPs qualify: outputs **nothing** (and skips download testing).

****

**Download speed filter set (`-sl`):**

With **`-debug` OFF** (same logic as latency filter):
- If at least 1 IP qualifies: outputs **only the qualifying IPs**.
- If 0 IPs qualify: outputs **nothing**.

With **`-debug` ON** (applies to download speed filtering only; latency filter still outputs nothing if 0 qualify):
- If at least 1 IP qualifies: outputs **only the qualifying IPs**.
- If 0 IPs qualify: outputs **all test results**.

</details>

****

#### \# Testing Specific IP(s)

<details>
<summary><code><strong>「 Click to expand 」</strong></code></summary>

****

**Method 1:** Pass IP/CIDR entries directly via flag.
```bash
# Windows (CMD)
cfst -ip 1.1.1.1,2.2.2.2/24,2606:4700::/32

# Linux
./cfst -ip 1.1.1.1,2.2.2.2/24,2606:4700::/32
```

****

**Method 2:** Write them to a text file, e.g., `1.txt`:

```
1.1.1.1
1.1.1.200
1.0.0.1/24
2606:4700::/32
```

> Single IPs may omit `/32` (`1.1.1.1` equals `1.1.1.1/32`).  
> `/24` covers the fourth octet (`1.0.0.1~1.0.0.255`).

Then pass `-f 1.txt`:

```bash
# Windows (CMD)
cfst -f 1.txt

# Linux
./cfst -f 1.txt

# Ranges like 1.0.0.1/24 pick one random IP per /24 by default; add -allip to test every IP.
```

</details>

****

#### \# All Download Speed Tests Show 0.00?

<details>
<summary><code><strong>「 Click to expand 」</strong></code></summary>

****
**\#\# How It Works:**

CFST download testing works essentially like pointing the test URL's domain to the candidate IP in your Hosts file and downloading it in a browser (similar to `curl -I --resolve test-domain:443:IP https://test-url`).

If every download speed result is `0.00 MB/s`, an error aborted every download request. There are three possible causes:

1. **Problem with the download test URL**
2. **Problem with the candidate IP addresses**
3. **Problem with your network**

****

**\#\# Troubleshooting with Debug Mode:**

First, **rerun your command with `-debug` appended** to print the exact error for each failed download test.

Common error messages (native Go errors):

1. `... read: connection reset by peer ...`  
**Connection reset**: the test URL or IP may be blocked (firewall/ISP), or the remote server rejected the connection.
2. `... HTTP status code: 403 ...`  
Self-explanatory **HTTP status code** error: `403` means access forbidden, `404` means the file was not found, etc.
3. `... context deadline exceeded (Client.Timeout exceeded while awaiting headers) ...`  
**Request timeout**: caused by IP/network issues or an overly short `-dt` duration (default 10s is usually plenty).
4. `... tls: handshake failure ...` or `... tls: failed to verify certificate ...`  
**TLS handshake / certificate mismatch**: the test URL and candidate IP do not match (e.g., testing a Fastly URL against Cloudflare IPs, or vice versa).
5. `... tls: failed to verify certificate: x509: certificate is valid for XXX.XX, not YYY.YY ...`  
The **SSL certificate does not cover the test URL's domain** — either the server's certificate is misconfigured, or the IP does not serve that domain.
6. `... tls: failed to verify certificate: x509: certificate has expired or is not yet valid: current time ...`  
The **SSL certificate is expired or not yet valid**, or the same mismatch as #4/#5.
7. `... tls: failed to verify certificate: x509: certificate signed by unknown authority.`  
**System CA certificate issue** preventing TLS verification (commonly seen in Termux; see the end of https://github.com/XIU2/CloudflareSpeedTest/discussions/61).

> If you hit another error you cannot resolve, open an Issue or Discussion and include the **full `-debug` output (or screenshot)**.

If troubleshooting the errors above still doesn't solve it, try these steps:

****

**1. Test URL issue:**

Try a few alternate download URLs from [#490](https://github.com/XIU2/CloudflareSpeedTest/discussions/490).

If another URL works, the previous URL was the culprit. (The default URL is a load-balanced redirect pointing to community mirrors whose availability varies by region; **self-hosting is recommended for stability** — see #490 for methods.)

If multiple URLs all return `0.00`, check the other possibilities.

****

**2. Candidate IP issue:**

Some IPs respond to TCP pings yet cannot establish HTTP connections (e.g., origin IPs or Enterprise-only IPs). Try testing a different set of IPs.

****

**3. Network issue:**

If testing over PC broadband, try tethering your phone via USB (Wi-Fi off, mobile data on, unplug Ethernet) and rerunning CFST. If speeds suddenly work, the issue is with your broadband network.

****

</details>

****

#### \# Accelerate All Cloudflare Sites at Once (No More Per-Domain Hosts Entries)

Originally, this project was created to speed up Cloudflare-hosted sites by **updating the Hosts file**.

As noted in [**#8**](https://github.com/XIU2/CloudflareSpeedTest/issues/8), adding domains one by one is tedious. Check out this guide: [**Still adding Hosts entries one by one? Accelerate all Cloudflare CDN sites locally!**](https://github.com/XIU2/CloudflareSpeedTest/discussions/71), as well as [using a local DNS service to rewrite resolved IPs](https://github.com/XIU2/CloudflareSpeedTest/discussions/317).

****

#### \# Auto-Update Hosts

See [**Discussions #312**](https://github.com/XIU2/CloudflareSpeedTest/discussions/312) for **Windows/Linux scripts that automatically update your Hosts file**!

****

## Feedback & Support

If you run into issues, please search [**Issues**](https://github.com/XIU2/CloudflareSpeedTest/issues) and [**Discussions**](https://github.com/XIU2/CloudflareSpeedTest/discussions) first (including [**Closed**](https://github.com/XIU2/CloudflareSpeedTest/issues?q=is%3Aissue+is%3Aclosed) ones).  
If you don't find a similar topic, open a new [**Issue**](https://github.com/XIU2/CloudflareSpeedTest/issues/new)!

> [!NOTE]
> **Note:** For topics unrelated to CFST bug reports or feature requests, please use the `💬 Discussions` tab.

****

## Buy Me a Coffee~ 🎉✨

![WeChat Tip](https://github.com/XIU2/XIU2/blob/master/img/zs-01.png)![Alipay Tip](https://github.com/XIU2/XIU2/blob/master/img/zs-02.png)

****

## Derivative Projects

- _[https://github.com/Hsia97/CFSTAPP](https://github.com/Hsia97/CFSTAPP)_  
_**CFST Android App [#638](https://github.com/XIU2/CloudflareSpeedTest/discussions/638)**_

- _https://github.com/xianshenglu/cloudflare-ip-tester-app_  
_**CFST Android App [#202](https://github.com/XIU2/CloudflareSpeedTest/discussions/320)**_

- _https://github.com/kimmax603/luci-app-cloudflarespeedtest_  
_**CFST OpenWrt LuCI Plugin [#651](https://github.com/XIU2/CloudflareSpeedTest/issues/651)**_

- _https://github.com/immortalwrt-collections/openwrt-cdnspeedtest_  
_**CFST OpenWrt Native Package [#64](https://github.com/XIU2/CloudflareSpeedTest/discussions/64)**_

- _https://github.com/GuangYu-yu/CloudflareST-Rust_  
_**CFST Rust Port**_

- _https://github.com/masgzy/CloudflareST_  
_**CFST Fork (Go)**_

- _https://github.com/hoseinnikkhah/CloudflareSpeedTest-English_  
_**English language version of CFST (Text language differences only) [#64](https://github.com/XIU2/CloudflareSpeedTest/issues/68)**_

> _This lists a selection of CFST-related projects previously mentioned in this repository. Let me know if any are missing~_

****

## Acknowledgements

- _https://github.com/Spedoske/CloudflareScanner_

> _Because that project hadn't been updated in a long time and I had many new requirements, I picked up Go to build on top of it._  
> _This software is based on that project, but has been **completely refactored with extensive new features and bug fixes** driven by user feedback._

****

## Building from Source

<details>
<summary><code><strong>「 Click to expand 」</strong></code></summary>

****

For convenience, the version string is injected at build time into `main.version` using `-ldflags`:

```bash
go build -ldflags "-s -w -X main.version=v1.0.0"
# Run inside the CloudflareSpeedTest directory to build a binary for your current OS/architecture with version v1.0.0
```

To cross-compile for another OS or architecture, set **GOOS** and **GOARCH**.

Example: compiling a **Linux amd64** binary on Windows:

```bat
SET GOOS=linux
SET GOARCH=amd64
go build -ldflags "-s -w -X main.version=v1.0.0"
```

Example: compiling a **Windows 386** binary on Linux:

```bash
GOOS=windows
GOARCH=386
go build -ldflags "-s -w -X main.version=v1.0.0"
```

> Run `go tool dist list` to see all supported OS/architecture combinations for your Go version.

****

For batch builds, store the version in a variable and write each binary to its own folder/filename with `-o`:

```bat
:: Windows
SET version=v1.0.0
SET GOOS=linux
SET GOARCH=amd64
go build -o Releases\cfst_linux_amd64\cfst -ldflags "-s -w -X main.version=%version%"
```

```bash
# Linux
version=v1.0.0
GOOS=windows
GOARCH=386
go build -o Releases/cfst_windows_386/cfst.exe -ldflags "-s -w -X main.version=${version}"
```

</details>

****

## License

The GPL-3.0 License.
