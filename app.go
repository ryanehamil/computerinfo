package main

import (
	"github.com/ryanehamil/computerinfo/src/utils"
)

// App holds the methods exposed to the frontend.
type App struct{}

// Info is everything the window displays.
type Info struct {
	ComputerName string               `json:"computerName"`
	Interfaces   []utils.NetInterface `json:"interfaces"`
}

func NewApp() *App {
	return &App{}
}

// GetInfo returns the computer name and current IP addresses.
// showAll includes virtual adapters, disconnected adapters, IPv6 and link-local addresses.
func (a *App) GetInfo(showAll bool) Info {
	return Info{
		ComputerName: utils.GetComputerName(),
		Interfaces:   utils.GetIPAddresses(showAll),
	}
}
