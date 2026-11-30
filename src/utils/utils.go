package utils

import (
	"net"
	"os"
	"strings"
)

// NetInterface is one network adapter and an IP address assigned to it.
type NetInterface struct {
	Name string `json:"name"`
	IP   string `json:"ip"`
	// Up is false when the adapter is disabled or disconnected.
	Up bool `json:"up"`
}

// virtualAdapterNames are name fragments (lowercase) of adapters created by
// hypervisors, containers and VPN-like tools rather than physical hardware.
var virtualAdapterNames = []string{
	"virtual",   // VirtualBox, "Virtual Ethernet" etc.
	"vmware",    // VMware Network Adapter VMnet1/VMnet8
	"vethernet", // Hyper-V / WSL / Docker switches
	"vbox",
	"hyper-v",
	"docker",
	"wsl",
}

// GetComputerName returns the Windows computer name, falling back to the OS hostname.
func GetComputerName() string {
	if name := os.Getenv("COMPUTERNAME"); name != "" {
		return name
	}
	name, _ := os.Hostname()
	return name
}

func isVirtualAdapter(name string) bool {
	lower := strings.ToLower(name)
	for _, fragment := range virtualAdapterNames {
		if strings.Contains(lower, fragment) {
			return true
		}
	}
	return false
}

// GetIPAddresses returns the computer's IP addresses.
//
// By default it lists only IPv4 addresses on adapters that are up, skipping
// loopback, link-local (169.254.x.x) and virtual adapters. With showAll it
// lists every non-loopback address on every adapter, including IPv6,
// link-local, virtual and disconnected adapters.
func GetIPAddresses(showAll bool) []NetInterface {
	netInterfaces, _ := net.Interfaces()

	addrs := []NetInterface{}
	for _, netInterface := range netInterfaces {
		up := netInterface.Flags&net.FlagUp != 0
		if !showAll && (!up || isVirtualAdapter(netInterface.Name)) {
			continue
		}

		address, _ := netInterface.Addrs()
		for _, addr := range address {
			ipnet, ok := addr.(*net.IPNet)
			if !ok || ipnet.IP.IsLoopback() {
				continue
			}
			ip := ipnet.IP
			if !showAll {
				if ip.IsLinkLocalUnicast() || ip.To4() == nil {
					continue
				}
				ip = ip.To4()
			}
			addrs = append(addrs, NetInterface{Name: netInterface.Name, IP: ip.String(), Up: up})
		}
	}

	return addrs
}
