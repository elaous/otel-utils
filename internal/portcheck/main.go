// Command portcheck prints the Go result for each input on stdin, for comparing ports.
package main

import (
	"encoding/json"
	"os"

	"github.com/elaous/otel-utils/report"
	"github.com/elaous/otel-utils/shape"
)

func main() {
	var in []string
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
		panic(err)
	}
	out := make([][]string, len(in))
	for i, s := range in {
		out[i] = []string{
			shape.Number(s), shape.Money(s), shape.Date(s), shape.Language(s), shape.Locale(s), shape.Script(s),
			report.Scrub(s),
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		panic(err)
	}
}
