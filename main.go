package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
)

func main() {
	var (
		cliMode  = flag.Bool("cli", false, "run in the terminal, without the window")
		headless = flag.Bool("headless", false, "serve the local page but do not open a browser")
		noStart  = flag.Bool("no-start", false, "open the page but do not start mining yet")
		port     = flag.Int("port", DefaultPort, "port of the local page on 127.0.0.1")
		showVer  = flag.Bool("version", false, "print the version and exit")
	)
	flag.Parse()

	if *showVer {
		fmt.Printf("Zecnero Miner for Linux v%s\n", AppVersion)
		return
	}

	eng := NewEngine(loadSettings())
	stop := make(chan struct{})
	go eng.Run(stop)
	defer eng.Shutdown()
	defer close(stop)

	if !*cliMode && !*headless && !uiAvailable() {
		fmt.Println("No desktop session found (DISPLAY and WAYLAND_DISPLAY are empty).")
		fmt.Println("Terminal mode it is. To keep the page for SSH port forwarding, run with --headless.")
		*cliMode = true
	}
	if *cliMode {
		runCLI(eng)
		return
	}

	url := "http://127.0.0.1:" + strconv.Itoa(*port) + "/"
	ln, err := listen(*port)
	if err != nil {
		// Another copy is already up: bring its window to the front.
		fmt.Println("Zecnero Miner is already running:", url)
		openBrowser(url)
		return
	}

	srv := newServer(eng, *port)
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		select {
		case <-srv.stop:
		default:
			close(srv.stop)
		}
	}()

	printBanner(eng, url, *headless)
	if !*noStart {
		eng.Start()
	}
	if !*headless && !openBrowser(url) {
		fmt.Println("Open this address in a browser:", url)
	}
	if err := srv.run(ln); err != nil {
		fmt.Fprintln(os.Stderr, "server error:", err)
	}
}
