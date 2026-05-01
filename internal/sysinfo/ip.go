package sysinfo

import (
	"errors"
	"net"

	"github.com/av1ppp/chafa-welcome/internal/config"
)

func collectLocalIp(conf *config.Config) (string, error) {
	ips, err := collectoLocalIpsV4()
	if err != nil {
		return "", err
	}
	for _, ip := range ips {
		if ip[0] == 192 && ip[1] == 168 {
			return ip.String(), nil
		}
	}
	if len(ips) == 0 {
		return "", errors.New("local ips not found")
	}
	return ips[0].String(), nil
}

func collectoLocalIpsV4() ([]net.IP, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	ips := []net.IP{}

	for _, i := range ifaces {
		addrs, err := i.Addrs()
		if err != nil {
			return nil, err
		}

		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip_ := ip.To4(); ip_ != nil {
				ips = append(ips, ip_)
			}
		}
	}

	return ips, nil
}

func collectGlobalIP(conf *config.Config) (string, error) {
	return execute("curl", "ifconfig.me")
}
