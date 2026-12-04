package system

import (
	"fmt"
	"runtime"
)

func PrintSummary() error {
	fmt.Println("Host summary")
	fmt.Printf("OS/architecture: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("Logical CPUs: %d\n", runtime.NumCPU())
	fmt.Println("Detailed CPU/RAM/process collectors are planned for the next milestone.")
	return nil
}
