@echo off
:: --------------------------------------------------------------
::	Project: CloudflareSpeedTest Auto-Update 3Proxy
::	Version: 1.0.6
::	Author: XIU2
::	Repo: https://github.com/XIU2/CloudflareSpeedTest
:: --------------------------------------------------------------
Setlocal Enabledelayedexpansion

:: Check whether administrator privileges have been granted

>nul 2>&1 "%SYSTEMROOT%\system32\cacls.exe" "%SYSTEMROOT%\system32\config\system" 

if '%errorlevel%' NEQ '0' (  
    goto UACPrompt  
) else ( goto gotAdmin )  

:: Write a temporary VBS script to relaunch this batch script as administrator

:UACPrompt  
    echo Set UAC = CreateObject^("Shell.Application"^) > "%temp%\getadmin.vbs" 
    echo UAC.ShellExecute "%~s0", "", "", "runas", 1 >> "%temp%\getadmin.vbs" 
    "%temp%\getadmin.vbs" 
    exit /B  

:: Delete the temporary VBS script if it exists
  
:gotAdmin  
    if exist "%temp%\getadmin.vbs" ( del "%temp%\getadmin.vbs" )  
    pushd "%CD%" 
    CD /D "%~dp0" 


:: Above checks/requests administrator privileges; below is the main script logic


:: If nowip_3proxy.txt does not exist, this is the first run
if not exist "nowip_3proxy.txt" (
    echo This script runs CFST to find the fastest IP and replaces the Cloudflare CDN IP in the 3Proxy config file.
    echo It redirects all Cloudflare CDN IPs to the fastest IP, accelerating all websites behind Cloudflare CDN without adding domains to Hosts one by one.
    echo Please read before using: https://github.com/XIU2/CloudflareSpeedTest/discussions/71
    echo.
    set /p nowip="Enter the Cloudflare CDN IP currently used by 3Proxy and press Enter (not required again later):"
    echo !nowip!>nowip_3proxy.txt
    echo.
)  

:: Read the current Cloudflare CDN IP from nowip_3proxy.txt
set /p nowip=<nowip_3proxy.txt
echo Starting speed test...


:: This RESET label is for users who want to loop speed tests until a matching IP is found.
:: To enable it, change the 3 `goto :STOP` lines below to `goto :RESET`.
:RESET


:: Add or modify CFST run arguments here; `echo.|` automatically presses Enter to exit (no need for -p 0)
echo.|cfst.exe -o "result_3proxy.txt"


:: Check whether the result file exists; if not, 0 IPs were returned
if not exist result_3proxy.txt (
    echo.
    echo CFST speed test returned 0 IPs, skipping remaining steps...
    goto :STOP
)

:: Get the fastest IP from the first data row
for /f "skip=1 tokens=1 delims=," %%i in ('more result_3proxy.txt') do (
    SET bestip=%%i
    goto :END
)

:END

:: Check whether the fastest IP is empty or unchanged from the old IP
if "%bestip%"=="" (
    echo.
    echo CFST speed test returned 0 IPs, skipping remaining steps...
    goto :STOP
)
if "%bestip%"=="%nowip%" (
    echo.
    echo CFST speed test returned 0 IPs, skipping remaining steps...
    goto :STOP
)


:: The code below is only needed when looping speed tests until a matching IP is found.
:: When a minimum download speed is specified and no IP satisfies all criteria, CFST outputs all tested IPs.
:: Therefore, when using -sl, remove the leading `::` comments below to check the line count (e.g., if -dn is 10, set the value to 11).
::set /a v=0
::for /f %%a in ('type result_3proxy.txt') do set /a v+=1
::if %v% GTR 11 (
::    echo.
::    echo CFST speed test did not find an IP matching all criteria, re-testing...
::    goto :RESET
::)


echo %bestip%>nowip_3proxy.txt
echo.
echo Old IP: %nowip%
echo New IP: %bestip%



:: Replace the quoted path below with your actual 3Proxy installation directory
CD /d "D:\Program Files\3Proxy"
:: Make sure 3Proxy is already verified working before running this script!



echo.
echo Backing up 3proxy.cfg file (3proxy.cfg_backup)...
copy 3proxy.cfg 3proxy.cfg_backup
echo.
echo Replacing...
(
    for /f "tokens=*" %%i in (3proxy.cfg_backup) do (
        set s=%%i
        set s=!s:%nowip%=%bestip%!
        echo !s!
        )
)>3proxy.cfg

net stop 3proxy
net start 3proxy

echo Done...
echo.
:STOP
pause 
