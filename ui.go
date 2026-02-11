package main

import (
	"fmt"
	"os"
	"time"

	"github.com/jedib0t/go-pretty/v6/table"
)

func printResultsTable(results []CheckResult) {
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"URL", "Status", "Duration", "Error"})
	
	for _, res := range results {
		status := fmt.Sprintf("%d", res.Status)
		
		if res.Error != nil {
			status = "ERR"
		} else if res.Status == 200 {
			status = fmt.Sprintf("OK (%d)", res.Status)
		}

		errMsg := ""
		if res.Error != nil {
			errMsg = res.Error.Error()
			if len(errMsg) > 40 {
				errMsg = errMsg[:37] + "..."
			}
		}

		t.AppendRow(table.Row{
			res.URL,
			status,
			res.Duration.Round(time.Millisecond),
			errMsg,
		})
	}
	
	t.SetStyle(table.StyleLight)
	t.Render()
}
