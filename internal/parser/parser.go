// Package parser extracts structured benchmark results from go test output.
package parser

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/bold-minds/bench/internal/model"
)

var pkgLine = regexp.MustCompile(`^pkg:\s+(\S+)`)

// Parse extracts benchmark results from raw go test -bench output.
// Results are grouped by package path. If no pkg: line is found, results
// are grouped under an empty string key.
func Parse(output string) ([]model.PackageResults, error) {
	var (
		currentPkg string
		byPkg      = make(map[string][]model.BenchmarkResult)
		order      []string
	)

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)

		if m := pkgLine.FindStringSubmatch(line); m != nil {
			currentPkg = m[1]
			if _, seen := byPkg[currentPkg]; !seen {
				order = append(order, currentPkg)
				byPkg[currentPkg] = nil
			}
			continue
		}

		r, ok := parseBenchLine(line)
		if !ok {
			continue
		}

		if _, seen := byPkg[currentPkg]; !seen {
			order = append(order, currentPkg)
		}

		byPkg[currentPkg] = append(byPkg[currentPkg], r)
	}

	results := make([]model.PackageResults, 0, len(order))
	for _, pkg := range order {
		results = append(results, model.PackageResults{
			PackagePath: pkg,
			Results:     byPkg[pkg],
		})
	}
	return results, nil
}

// parseBenchLine reads one result line of the form
//
//	BenchmarkName-8  <iterations>  <value> <unit>  <value> <unit> ...
//
// keeping ns/op, B/op and allocs/op whatever their position, so MB/s
// (b.SetBytes) and b.ReportMetric columns in between are skipped instead
// of hiding B/op and allocs/op. Lines without ns/op are not results.
func parseBenchLine(line string) (model.BenchmarkResult, bool) {
	fields := strings.Fields(line)
	if len(fields) < 4 || !strings.HasPrefix(fields[0], "Benchmark") {
		return model.BenchmarkResult{}, false
	}
	if _, err := strconv.ParseUint(fields[1], 10, 64); err != nil {
		return model.BenchmarkResult{}, false
	}

	r := model.BenchmarkResult{Name: fields[0]}
	haveNs := false
	for i := 2; i+1 < len(fields); i += 2 {
		v, err := strconv.ParseFloat(fields[i], 64)
		if err != nil {
			return model.BenchmarkResult{}, false
		}
		switch fields[i+1] {
		case "ns/op":
			r.NsOp, haveNs = v, true
		case "B/op":
			r.BOp = int(v)
		case "allocs/op":
			r.AllocsOp = int(v)
		}
	}
	return r, haveNs
}
