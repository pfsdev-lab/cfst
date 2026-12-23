#!/usr/bin/env bash
PATH=/bin:/sbin:/usr/bin:/usr/sbin:/usr/local/bin:/usr/local/sbin:~/bin
export PATH
# --------------------------------------------------------------
#	Project: CloudflareSpeedTest Auto-Update dnsmasq Config
#	Version: 1.0.1
#	Author: XIU2,Sving1024
#	Repo: https://github.com/XIU2/CloudflareSpeedTest
# --------------------------------------------------------------

_UPDATE() {
	echo -e "Starting speed test..."
	BESTIP=""
	BESTIP_IPV6="::"
	# Add or modify CFST run arguments here
	./cfst -o "result_hosts.txt"
	# Uncomment to also speed-test IPv6
	#./cfst -o "result_hosts_ipv6.txt" -f ipv6.txt

	# To loop speed tests until a matching IP is found, change the two `exit 0` below to `_UPDATE`
	[[ ! -e "result_hosts.txt" ]] && echo "CFST speed test returned 0 IPs, skipping remaining steps..." && exit 0

	# The line below is only needed when looping speed tests until a matching IP is found.
	# When a minimum download speed is specified and no IP satisfies all criteria, CFST outputs all tested IPs.
	# Therefore, when using -sl, uncomment the line below to check the line count (e.g., if -dn is 10, set the threshold to 11).
	#[[ $(cat result_hosts.txt|wc -l) > 11 ]] && echo "CFST speed test did not find an IP matching all criteria, re-testing..." && _UPDATE

	BESTIP=$(sed -n "2,1p" result_hosts.txt | awk -F, '{print $1}')
	# Uncomment to also use the fastest IPv6 result
	#BESTIP_IPV6=$(sed -n "2,1p" result_hosts_ipv6.txt | awk -F, '{print $1}')

	if [[ -z "${BESTIP}" ]]; then
		echo "CFST speed test returned 0 IPs, skipping remaining steps..."
		exit 0
	fi
	echo ${BESTIP} > nowip_hosts.txt
	echo -e "Best IPv4 IP is ${BESTIP}\n"
	# Uncomment to print the fastest IPv6 result
	#echo -e "Best IPv6 IP is ${BESTIP_IPV6}\n"

    [[ -f cloudflare.conf ]] && rm cloudflare.conf

    cat site.conf | while read domain
    do
        if [[ ${domain:0:1} != "#" && ${domain} != "" ]]; then 
			echo "address=/${domain}/${BESTIP}" >> "cloudflare.conf"
			echo "address=/${domain}/${BESTIP_IPV6}" >> "cloudflare.conf"
		fi
    done

    [[ -f /etc/dnsmasq.d/cloudflare.conf ]] && rm /etc/dnsmasq.d/cloudflare.conf
    cp cloudflare.conf /etc/dnsmasq.d/cloudflare.conf
    systemctl restart dnsmasq.service
}

_UPDATE