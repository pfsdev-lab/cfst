@echo off
:: --------------------------------------------------------------
::	Project: CloudflareSpeedTest Auto-Update DNS Records
::	Version: 1.0.6
::	Author: XIU2
::	Repo: https://github.com/XIU2/CloudflareSpeedTest
:: --------------------------------------------------------------
Setlocal Enabledelayedexpansion

:: Add or modify CFST run arguments here; `echo.|` automatically presses Enter to exit (no need for -p 0)
echo.|cfst.exe -o "result_ddns.txt"

:: Check whether the result file exists; if not, 0 IPs were returned
if not exist result_ddns.txt (
    echo.
    echo CFST speed test returned 0 IPs, skipping remaining steps...
    goto :END
)

for /f "skip=1 tokens=1 delims=," %%i in (result_ddns.txt) do (
    Echo %%i
    if "%%i"=="" (
        echo.
        echo CFST speed test returned 0 IPs, skipping remaining steps...
        goto :END
    )
::  API Key mode (global permissions)
    curl -X PUT "https://api.cloudflare.com/client/v4/zones/ZONE_ID/dns_records/DNS_RECORD_ID" ^
            -H "X-Auth-Email: ACCOUNT_EMAIL" ^
            -H "X-Auth-Key: API_KEY" ^
            -H "Content-Type: application/json" ^
            --data "{\"type\":\"A\",\"name\":\"FULL_DOMAIN_NAME\",\"content\":\"%%i\",\"ttl\":1,\"proxied\":true}"
::  API Token mode (scoped permissions). To use this mode, delete or comment out the block above and remove the leading "::" below.
::    curl -X PUT "https://api.cloudflare.com/client/v4/zones/ZONE_ID/dns_records/DNS_RECORD_ID" ^
::            -H "Authorization: Bearer API_TOKEN" ^
::            -H "Content-Type: application/json" ^
::            --data "{\"type\":\"A\",\"name\":\"FULL_DOMAIN_NAME\",\"content\":\"%%i\",\"ttl\":1,\"proxied\":true}"

        goto :END
)
:END
pause
