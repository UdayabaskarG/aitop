package gpu

import (
	"fmt"
	"os/exec"
	"strings"
)

func PrintSummary() error {
	path, err := exec.LookPath("nvidia-smi")
	if err != nil {
		fmt.Println("NVIDIA GPU tooling not detected (nvidia-smi is not in PATH).")
		fmt.Println("Install a supported NVIDIA driver to enable this collector.")
		return nil
	}

	cmd := exec.Command(path, "--query-gpu=index,name,utilization.gpu,memory.used,memory.total,temperature.gpu,power.draw", "--format=csv")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("nvidia-smi query failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	fmt.Print(string(out))
	return nil
}
