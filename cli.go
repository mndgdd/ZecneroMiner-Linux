package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func printBanner(eng *Engine, url string, headless bool) {
	s := eng.Settings()
	fmt.Printf("Zecnero Miner for Linux v%s\n", AppVersion)
	fmt.Printf("Miner : %s\n", orNone(eng.minerPath))
	fmt.Printf("Wallet: %s\n", s.Wallet)
	fmt.Printf("Threads: %d   Mode: %s   Pool: %s\n", s.Threads, s.Mode, s.Pool)
	if eng.minerPath == "" {
		fmt.Println("WARNING: xmrig-zecnero not found. Run install.sh, or put it next to this program.")
	}
	if headless {
		fmt.Println("Headless. The page is served on", url, "- forward the port and open it locally.")
	} else if url == "" {
		fmt.Println("Terminal mode: no page, no browser. Mining runs until you type stop or quit.")
	} else {
		fmt.Println("Page  :", url, "(minimize this window; mining keeps running while it is open)")
	}
	if url == "" {
		fmt.Println("Stop  : Ctrl+C here, or the stop command")
	} else {
		fmt.Println("Stop  : Ctrl+C here, or the Stop button in the page")
	}
	fmt.Println()
}

func runCLI(eng *Engine) {
	printBanner(eng, "", false)
	eng.Start()
	fmt.Println("Commands: start | stop | status | wallet <nu1...> | threads <n> | mode pool|solo | pool official|suprnova | log | help | quit")
	in := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("zecnero> ")
		line, err := in.ReadString('\n')
		if err != nil {
			fmt.Println()
			return
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		switch strings.ToLower(fields[0]) {
		case "start":
			eng.Start()
			fmt.Println("mining started")
		case "stop", "pause":
			eng.Stop()
			fmt.Println("mining stopped")
		case "status":
			printStatus(eng)
		case "wallet":
			if len(fields) < 2 {
				fmt.Println("usage: wallet <nu1...>")
				continue
			}
			s := eng.Settings()
			s.Wallet = fields[1]
			if err := eng.Apply(s); err != nil {
				fmt.Println("rejected:", err)
				continue
			}
			fmt.Println("wallet saved, miner restarted")
		case "threads":
			if len(fields) < 2 {
				fmt.Println("usage: threads <n>")
				continue
			}
			n, err := strconv.Atoi(fields[1])
			if err != nil || n < 1 {
				fmt.Println("threads must be a positive number")
				continue
			}
			s := eng.Settings()
			s.Threads = n
			if err := eng.Apply(s); err != nil {
				fmt.Println("rejected:", err)
				continue
			}
			fmt.Printf("threads set to %d, miner restarted\n", n)
		case "mode":
			if len(fields) < 2 || (fields[1] != "pool" && fields[1] != "solo") {
				fmt.Println("usage: mode pool|solo")
				continue
			}
			s := eng.Settings()
			s.Mode = fields[1]
			if err := eng.Apply(s); err != nil {
				fmt.Println("rejected:", err)
				continue
			}
			if fields[1] == "solo" && officialCLI() == "" {
				fmt.Println("solo needs the official node: run install-miner.sh first")
			}
			fmt.Println("mode set to", fields[1])
		case "pool":
			if len(fields) < 2 || (fields[1] != "official" && fields[1] != "suprnova") {
				fmt.Println("usage: pool official|suprnova")
				continue
			}
			s := eng.Settings()
			s.Pool = fields[1]
			if err := eng.Apply(s); err != nil {
				fmt.Println("rejected:", err)
				continue
			}
			fmt.Println("pool set to", fields[1], "- miner restarted")
		case "log":
			fmt.Println(eng.Log())
		case "quit", "exit":
			eng.Shutdown()
			return
		case "help":
			fmt.Println("start | stop | status | wallet <nu1...> | threads <n> | mode pool|solo | pool official|suprnova | log | quit")
		default:
			fmt.Println("unknown command, type help")
		}
	}
}

func printStatus(eng *Engine) {
	st := eng.State()
	state := "mining"
	if st.Paused {
		state = "paused"
	} else if !st.Mining {
		state = "starting"
	}
	fmt.Printf("state  : %s   mode: %s   pool: %s   threads: %d\n", state, st.Mode, st.Pool, st.Threads)
	fmt.Printf("hash   : %s  (10s)  %s (60s)  %s (15m)\n",
		fmtHash(st.Hash10), fmtHash(st.Hash60), fmtHash(st.Hash900))
	fmt.Printf("ping   : %d ms   uptime: %dm\n", st.Ping, st.UptimeMin)
	fmt.Printf("mined  : %.6f / %.1f ZMR\n", st.Balance, st.PayTo)
	fmt.Printf("wallet : %s\n", st.Wallet)
	if st.Error != "" {
		fmt.Println("last error:", st.Error)
	}
	if st.Mode == "solo" && officialCLI() != "" {
		fmt.Println("--- official zecnero-miner status ---")
		fmt.Println(SoloStatus())
	}
	if st.MinerFound == false {
		fmt.Println("miner binary missing: run install.sh")
	}
}

func fmtHash(h float64) string {
	switch {
	case h >= 1e6:
		return fmt.Sprintf("%.2f MH/s", h/1e6)
	case h >= 1e3:
		return fmt.Sprintf("%.2f kH/s", h/1e3)
	default:
		return fmt.Sprintf("%.0f H/s", h)
	}
}

func orNone(s string) string {
	if s == "" {
		return "(not found)"
	}
	return s
}
