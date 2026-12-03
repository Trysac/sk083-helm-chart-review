// Command helmrev reviews Helm charts offline.
package main

import (
	"os"

	"github.com/Trysac/sk083-helm-chart-review"
)

func main() {
	os.Exit(helmchartreview.Run(os.Args[1:], os.Stdout, os.Stderr))
}
