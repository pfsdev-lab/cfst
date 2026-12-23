# XIU2/CloudflareSpeedTest - Scripts

These are scripts that invoke **CFST** and **extend it with additional custom functionality**.

****
> [!TIP]
> The reason I built CFST as a **command-line program** is **versatility**. It is impossible to cram every requirement into the software itself (especially **personalized or niche** ones) — doing so would not only increase maintenance effort, but also make the software bloated (`"becoming the very thing I hate"`). One major advantage of a CLI tool is that it **can easily be combined with other software and scripts**.

For example, the scripts below implement extra workflows as external wrappers.

> In short, a script invokes CFST to run the speed test and collect results, then ***decides freely based on your needs*** how to process them (such as updating the Hosts file, etc.).

Overall, these scripts are fairly simple with single-purpose functionality. Besides meeting some users' needs, they serve ***more as example references for integrating CFST with scripts***. Users who know scripting or programming can easily build **custom, self-sufficient** solutions.

Of course, if you have a handy script of your own, feel free to share it via [**Issues**](https://github.com/XIU2/CloudflareSpeedTest/issues), [**Discussions**](https://github.com/XIU2/CloudflareSpeedTest/discussions), or **Pull requests** so it can be added here for more people to use!

> Tip: Click the three-line menu icon in the top-right corner to view the table of contents~

****
## 📑 cfst_hosts.sh / cfst_hosts.bat (Included in release archive)

Runs CFST to find the fastest IP and replaces the old CDN IP in the Hosts file.

> **Author:** [@XIU2](https://github.com/xiu2)  
> **Usage / Feedback: https://github.com/XIU2/CloudflareSpeedTest/discussions/312**

<details>
<summary><code><strong>「 Changelog 」</strong></code></summary>

****

#### Dec 15, 2025 — v1.0.5 (cfst_hosts.bat)
 - **1. Fixed** an issue where the first-line IP could not be retrieved on newer CFST versions

#### Dec 17, 2021 — v1.0.4
 - **1. Improved** the [loop speed test until a matching IP is found] feature, fixing an issue where it did not re-test when a lower download speed limit was set (commented out by default)

#### Dec 17, 2021 — v1.0.3
 - **1. Added** option to loop speed tests until a matching IP is found (commented out by default)
 - **2. Optimized** code

#### Sep 29, 2021 — v1.0.2
 - **1. Fixed** an issue where the script did not exit when the speed test returned 0 IPs

#### Apr 29, 2021 — v1.0.1
 - **1. Improved** so `-p 0` is no longer needed to bypass the Enter-to-exit prompt (results can now be displayed without hanging on exit)

#### Jan 28, 2021 — v1.0.0
 - **1. Released** the first version

</details>

****

## 📑 cfst_3proxy.bat (Included in release archive)

Runs CFST to find the fastest IP and replaces the old Cloudflare CDN IP in the 3Proxy configuration file.  
Redirects all Cloudflare CDN IPs to the fastest IP, accelerating all websites behind Cloudflare CDN once and for all (without adding domains to Hosts one by one).

> **Author:** [@XIU2](https://github.com/xiu2)  
> **Usage / Feedback: https://github.com/XIU2/CloudflareSpeedTest/discussions/71**

<details>
<summary><code><strong>「 Changelog 」</strong></code></summary>

****

#### Dec 15, 2025 — v1.0.6
 - **1. Fixed** an issue where the first-line IP could not be retrieved on newer CFST versions

#### Dec 17, 2021 — v1.0.5
 - **1. Improved** the [loop speed test until a matching IP is found] feature, fixing an issue where it did not re-test when a lower download speed limit was set (commented out by default)

#### Dec 17, 2021 — v1.0.4
 - **1. Added** option to loop speed tests until a matching IP is found (commented out by default)
 - **2. Optimized** code

#### Sep 29, 2021 — v1.0.3
 - **1. Fixed** an issue where the script did not exit when the speed test returned 0 IPs

#### Apr 29, 2021 — v1.0.2
 - **1. Improved** so `-p 0` is no longer needed to bypass the Enter-to-exit prompt (results can now be displayed without hanging on exit)

#### Mar 16, 2021 — v1.0.1
 - **1. Improved** code and comments

#### Mar 13, 2021 — v1.0.0
 - **1. Released** the first version

</details>

****

## 📑 cfst_dnspod.sh

If your domain is hosted on **DNSPod**, you can use the official DNSPod API to automatically update DNS records!  
Runs CFST to obtain the fastest IP and updates the DNS record to that IP via the API.

> **Author:** [@imashen](https://github.com/imashen)  
> **Usage / Feedback: https://github.com/XIU2/CloudflareSpeedTest/pull/533**

<details>
<summary><code><strong>「 Changelog 」</strong></code></summary>

****

#### Aug 06, 2024 — v1.0.0
 - **1. Released** the first version

</details>

****

## 📑 cfst_ddns.sh / cfst_ddns.bat

If your domain is hosted on **Cloudflare**, you can use the official Cloudflare API to automatically update DNS records!  
Runs CFST to obtain the fastest IP and updates the DNS record to that IP via the Cloudflare API.

> **Author:** [@XIU2](https://github.com/xiu2)  
> **Usage / Feedback: https://github.com/XIU2/CloudflareSpeedTest/discussions/481**

<details>
<summary><code><strong>「 Changelog 」</strong></code></summary>

****

#### Dec 15, 2025 — v1.0.6 (cfst_ddns.bat)
 - **1. Fixed** an issue where the first-line IP could not be retrieved on newer CFST versions

#### Oct 06, 2024 — v1.0.5
 - **1. Added** support for API Token authentication (unlike global API Keys, API Tokens allow fine-grained permissions)

#### Dec 17, 2021 — v1.0.4
 - **1. Added** option to loop speed tests until a matching IP is found (commented out by default)
 - **2. Optimized** code

#### Sep 29, 2021 — v1.0.3
 - **1. Fixed** an issue where the script did not exit when the speed test returned 0 IPs

#### Apr 29, 2021 — v1.0.2
 - **1. Improved** so `-p 0` is no longer needed to bypass the Enter-to-exit prompt (results can now be displayed without hanging on exit)

#### Jan 27, 2021 — v1.0.1
 - **1. Improved** to read configuration from a file

#### Jan 26, 2021 — v1.0.0
 - **1. Released** the first version

</details>

****

## 📑 cfst_dnsmasq.sh

Runs CFST to find the fastest IP and replaces the old Cloudflare CDN IP in the dnsmasq configuration file.

> **Author:** [@Sving1024](https://github.com/Sving1024)  
> **Usage / Feedback: https://github.com/XIU2/CloudflareSpeedTest/discussions/566**

<details>
<summary><code><strong>「 Changelog 」</strong></code></summary>

****

#### Jan 22, 2025 — v1.0.1
 - **1. Fixed** an IPv6 issue

#### Dec 28, 2024 — v1.0.0
 - **1. Released** the first version

</details>

****

## Feature Requests / Feedback

If you run into any issues using these scripts, please check the corresponding **`Usage / Feedback`** thread first to see if someone has already asked about it.  
If not, comment directly in that thread to ask the author.