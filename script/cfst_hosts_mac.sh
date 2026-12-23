#!/usr/bin/env bash
PATH=/bin:/sbin:/usr/bin:/usr/sbin:/usr/local/bin:/usr/local/sbin:~/bin
export PATH
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"
# --------------------------------------------------------------
#	Project: CloudflareSpeedTest Auto-Update Hosts
#	Version: 1.0.4
#	Author: XIU2
#	Repo: https://github.com/XIU2/CloudflareSpeedTest
# --------------------------------------------------------------

_CHECK() {
	while true
		do
		if [[ ! -e "nowip_hosts.txt" ]]; then
			echo -e "This script runs CFST to find the fastest IP and replaces the Cloudflare CDN IP in your Hosts file.\nPlease read first: https://github.com/XIU2/CloudflareSpeedTest/issues/42#issuecomment-768273848"
			echo -e "For first-time use, please set all Cloudflare CDN IPs in your Hosts file to the same IP."
			read -e -p "Enter that Cloudflare CDN IP and press Enter (not required again later): " NOWIP
			if [[ ! -z "${NOWIP}" ]]; then
				echo ${NOWIP} > nowip_hosts.txt
				break
			else
				echo "The IP cannot be empty!"
			fi
		else
			break
		fi
	done
}

_UPDATE() {
	echo -e "Starting speed test..."
	NOWIP=$(head -1 nowip_hosts.txt)

	# Add or modify CFST run arguments here
	./cfst -o "result_hosts.txt"

	# To loop speed tests until a matching IP is found, change the two `exit 0` below to `_UPDATE`
	[[ ! -e "result_hosts.txt" ]] && echo "CFST speed test returned 0 IPs, skipping remaining steps..." && exit 0

	# The line below is only needed when looping speed tests until a matching IP is found.
	# When a minimum download speed is specified and no IP satisfies all criteria, CFST outputs all tested IPs.
	# Therefore, when using -sl, uncomment the line below to check the line count (e.g., if -dn is 10, set the threshold to 11).
	#[[ $(cat result_hosts.txt|wc -l) > 11 ]] && echo "CFST speed test did not find an IP matching all criteria, re-testing..." && _UPDATE


	BESTIP=$(sed -n "2,1p" result_hosts.txt | awk -F, '{print $1}')
	if [[ -z "${BESTIP}" ]]; then
		echo "CFST speed test returned 0 IPs, skipping remaining steps..."
		exit 0
	fi
	echo ${BESTIP} > nowip_hosts.txt
	echo -e "\nOld IP: ${NOWIP}\nNew IP: ${BESTIP}\n"

	echo "Backing up Hosts file (hosts_backup)..."
	\cp -f /etc/hosts /etc/hosts_backup

	echo -e "Replacing..."
	sed -i '' 's/'${NOWIP}'/'${BESTIP}'/g' /etc/hosts
	echo -e "Done..."
}

_CHECK
_UPDATE