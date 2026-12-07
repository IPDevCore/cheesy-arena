// Copyright 2014 Team 254. All Rights Reserved.
// Author: pat@patfairbank.com (Patrick Fairbank)

package main

import (
	"flag"
	"github.com/Team254/cheesy-arena/field"
	"github.com/Team254/cheesy-arena/network"
	"github.com/Team254/cheesy-arena/web"
	"log"
)

// Main entry point for the application.
func main() {
	// Talos-Shop: these flags let this run next to talos-match and the shop dashboard on one gateway. The defaults are
	// upstream's, so running without flags behaves exactly as before.
	httpPort := flag.Int("port", 8080, "Port for the web interface (the shop dashboard already uses 8080)")
	flag.StringVar(&web.BindAddress, "bind", "", "Address the web interface binds (default: all interfaces)")
	eventDbPath := flag.String("db", "./event.db", "Path of the event database")
	flag.StringVar(&network.ServerIpAddress, "server-ip", network.ServerIpAddress,
		"Address the driver station listeners bind (talos-match owns 10.0.100.5; use 127.0.0.1 to leave it alone)")
	flag.BoolVar(&network.DevMode, "dev", false, "Bind driver station listeners to all IP addresses for development")
	flag.Parse()

	arena, err := field.NewArena(*eventDbPath)
	if err != nil {
		log.Fatalln("Error during startup: ", err)
	}

	// Start the web server in a separate goroutine.
	web := web.NewWeb(arena)
	go web.ServeWebInterface(*httpPort)

	// Run the arena state machine in the main thread.
	arena.Run()
}
