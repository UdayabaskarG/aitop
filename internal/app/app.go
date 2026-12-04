package app

import (
	"fmt"
	"strings"

	"github.com/UdayabaskarG/aitop/internal/gpu"
	"github.com/UdayabaskarG/aitop/internal/system"
)

func Run(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" {
		printHelp()
		return nil
	}

	switch strings.ToLower(args[0]) {
	case "gpu":
		return gpu.PrintSummary()
	case "system":
		return system.PrintSummary()
	case "version":
		fmt.Println("aitop dev")
		return nil
	default:
		return fmt.Errorf("unknown command %q (try: aitop help)", args[0])
	}
}

func printHelp() {
	fmt.Println(`AITop — Monitor Everything. Optimize Intelligence.

Usage:
  aitop              Start the interactive dashboard (coming soon)
  aitop gpu          Show NVIDIA GPU summary
  aitop system       Show host system summary
  aitop version      Show version
  aitop help         Show help`)
}
