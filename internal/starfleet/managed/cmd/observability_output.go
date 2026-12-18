package cmd

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/pgEdge/pgedge-cli/internal/metricfmt"
	"github.com/pgEdge/pgedge-cli/internal/module"
	"github.com/pgEdge/pgedge-cli/internal/output"
	"github.com/pgEdge/pgedge-cli/internal/starfleet/managed/api"
	"github.com/spf13/pflag"
)

// logsMaxLinesDefault is the page the API returns when --max-lines is
// omitted. It decides when the limit note fires, so
// TestLogsMaxLinesBoundsMatchSpec pins it to the spec's default.
const logsMaxLinesDefault = 100

// logFilter is --level and --contains. The API filters nothing, so
// both apply to the records one fetch returned, never to the window.
type logFilter struct {
	levels   []string
	contains string
}

func addLogFilterFlags(f *pflag.FlagSet, lf *logFilter) {
	f.StringSliceVar(&lf.levels, "level", nil,
		"Keep records at these levels, comma-separated (e.g. error,fatal)")
	f.StringVar(&lf.contains, "contains", "",
		"Keep records whose message contains this text, any case")
}

// validateLogFilter refuses an empty --level entry or --contains,
// which would otherwise match nothing or everything without saying so.
func validateLogFilter(rt *module.Runtime, f *pflag.FlagSet,
	lf *logFilter,
) error {
	if f.Changed("level") && len(lf.levels) == 0 {
		return newExitError(
			"invalid --level value: a level name cannot be empty",
			ExitUsage)
	}
	for i, l := range lf.levels {
		lf.levels[i] = strings.TrimSpace(l)
		if lf.levels[i] == "" {
			return newExitError(
				"invalid --level value: a level name cannot be empty",
				ExitUsage)
		}
	}
	if f.Changed("contains") && lf.contains == "" {
		return newExitError(
			"invalid --contains value: the text cannot be empty",
			ExitUsage)
	}
	if lf.active() {
		rt.DryRun.Pass("log filter accepted")
	}
	return nil
}

func (lf logFilter) active() bool {
	return len(lf.levels) > 0 || lf.contains != ""
}

// keep reports whether a raw record passes. A record with no readable
// level fails a --level filter: nothing says what level it was.
func (lf logFilter) keep(r map[string]interface{}) bool {
	if len(lf.levels) > 0 {
		level, _ := r["level"].(string)
		matched := false
		for _, want := range lf.levels {
			if strings.EqualFold(level, want) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	if lf.contains != "" {
		msg, _ := r["message"].(string)
		if !strings.Contains(strings.ToLower(msg),
			strings.ToLower(lf.contains)) {
			return false
		}
	}
	return true
}

// renderLogs prints one logs response, filtered, for database and
// branch logs alike. limit is --max-lines, or 0 when it was omitted.
func renderLogs(rt *module.Runtime, resp *api.DatabaseLogsResponse,
	lf logFilter, limit int,
) error {
	var fetched []map[string]interface{}
	if resp != nil {
		fetched = resp.Logs
	}
	kept := fetched
	if lf.active() && fetched != nil {
		kept = make([]map[string]interface{}, 0, len(fetched))
		for _, r := range fetched {
			if lf.keep(r) {
				kept = append(kept, r)
			}
		}
	}

	if rt.Output.Structured() {
		if resp == nil || !lf.active() {
			return rt.Output.Print(resp, nil)
		}
		return rt.Output.Print(&api.DatabaseLogsResponse{Logs: kept}, nil)
	}

	if len(fetched) == 0 {
		fmt.Fprintln(rt.Stderr, "No logs found.")
		return nil
	}
	records := databaseLogRecordsFrom(kept)
	// Escaped, because time, level and message share one
	// line, so a newline in any of them would forge a second line that
	// reads as a real record, the hazard internal/controlplane/cmd/task.go
	// guards against. Level is a column padded with %-*s, not content.
	//
	// Time is CLI-generated today, but it is escaped too: the keys are
	// observed, not contracted, so a future passthrough must not become
	// the one unescaped column.
	for _, rec := range records {
		fmt.Fprintf(rt.Stdout, "%s  %-*s  %s\n",
			output.Sanitize(rec.Time), logLevelWidth,
			output.Sanitize(rec.Level),
			output.Sanitize(rec.Message))
	}
	// Last, so it survives a reader that keeps only the head and tail of
	// a long output.
	fmt.Fprint(rt.Stderr, logsSummary(kept, len(fetched), lf.active()))
	fmt.Fprint(rt.Stderr, logsLimitNote(fetched, limit))
	return nil
}

// logsSummary is the count line: how many records, over what span.
func logsSummary(kept []map[string]interface{}, fetched int,
	filtered bool,
) string {
	count := fmt.Sprintf("%d records", len(kept))
	if filtered {
		count = fmt.Sprintf("%d of %d fetched records match", len(kept),
			fetched)
	}
	if len(kept) == 0 {
		return count + ".\n"
	}
	oldest, newest, ok := logsSpan(kept)
	if !ok {
		return count + ".\n"
	}
	return fmt.Sprintf("%s, %s to %s.\n", count, oldest, newest)
}

// logsSpan reads the oldest and newest readable time. It keeps the
// milliseconds a record line drops, because the oldest is the
// --end-time a reader pages back with, and a whole second would skip
// records earlier in that second.
func logsSpan(
	records []map[string]interface{},
) (oldest, newest string, ok bool) {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, r := range records {
		ms, isNum := r["time"].(float64)
		if !isNum {
			continue
		}
		lo = math.Min(lo, ms)
		hi = math.Max(hi, ms)
	}
	if math.IsInf(lo, 1) {
		return "", "", false
	}
	render := func(ms float64) string {
		return time.UnixMilli(int64(ms)).UTC().
			Format("2006-01-02T15:04:05.000Z07:00")
	}
	return render(lo), render(hi), true
}

// logsLimitNote fires when a fetch filled its page, so older records in
// the window may not have been read. A filter cannot see them either.
// It names the oldest FETCHED time, not the oldest kept one: a filter
// that kept nothing still leaves a place to page back from.
func logsLimitNote(fetched []map[string]interface{}, limit int) string {
	if limit <= 0 {
		limit = logsMaxLinesDefault
	}
	if len(fetched) < limit {
		return ""
	}
	fix := "move --end-time earlier to read them"
	if oldest, _, ok := logsSpan(fetched); ok {
		fix = "read again with --end-time " + oldest + " to read them"
	}
	if limit < logsMaxLinesMax {
		fix = fmt.Sprintf("raise --max-lines (%d at most) or %s",
			logsMaxLinesMax, fix)
	}
	return fmt.Sprintf("The fetch reached the --max-lines limit of %d, "+
		"so older records in the window may not have been read; %s.\n",
		limit, fix)
}

// validateMetricsEvery refuses a --every below one second, and any
// --every with text output, which summarises every sample instead.
func validateMetricsEvery(rt *module.Runtime, every time.Duration) error {
	if !rt.Output.Structured() {
		return newExitError("--every applies to -o json and -o yaml; "+
			"text output already summarises every sample", ExitUsage)
	}
	if every < time.Second {
		return newExitError(fmt.Sprintf(
			"invalid --every value %s: expected 1s or more", every),
			ExitUsage)
	}
	rt.DryRun.Pass("every %s accepted", every)
	return nil
}

// thinSeries keeps, in each --every bucket of the time column, the rows
// at that bucket's newest time, so instances sharing a timestamp stay
// together. Buckets are aligned to the epoch, not to the first row. A
// row with no readable time is kept, and a series with no time column
// is returned whole: neither can be placed in a bucket.
func thinSeries(s api.MetricSeries, every time.Duration) api.MetricSeries {
	timeIdx := columnIndex(s.Columns, "time")
	if timeIdx < 0 {
		return s
	}
	width := float64(every) / float64(time.Millisecond)
	newest := map[float64]float64{}
	for i := range s.Values {
		if t, ok := sampleTime(s, timeIdx, i); ok {
			b := math.Floor(t / width)
			if cur, seen := newest[b]; !seen || t > cur {
				newest[b] = t
			}
		}
	}
	out := s
	out.Values = make([][]interface{}, 0, len(newest))
	for i, row := range s.Values {
		t, ok := sampleTime(s, timeIdx, i)
		if !ok || newest[math.Floor(t/width)] == t {
			out.Values = append(out.Values, row)
		}
	}
	return out
}

// renderMetrics prints one metrics response, for database and branch
// metrics alike. Text output is one row per metric: VALUE from the
// newest complete sample, MIN and MAX across every sample.
func renderMetrics(rt *module.Runtime, resp *api.MetricSeriesContainer,
	f *pflag.FlagSet, every time.Duration,
	window, startTime, endTime string,
) error {
	if rt.Output.Structured() {
		if resp == nil || every == 0 {
			return rt.Output.Print(resp, nil)
		}
		thinned := &api.MetricSeriesContainer{
			Series: make([]api.MetricSeries, 0, len(resp.Series)),
		}
		for _, s := range resp.Series {
			thinned.Series = append(thinned.Series, thinSeries(s, every))
		}
		return rt.Output.Print(thinned, nil)
	}

	var rows []output.Row
	var notes []string
	if resp != nil {
		for _, s := range resp.Series {
			latest, note := newestUsableSample(s)
			if len(latest) == 0 {
				continue
			}
			if note != "" {
				notes = append(notes, note)
			}
			if n := singleSampleNote(s); n != "" {
				notes = append(notes, n)
			}
			notes = append(notes, sampleCountNote(s))
			for i, name := range s.Columns {
				lo, hi := columnRange(s, i)
				value := metricMissing
				if i < len(latest) {
					value = metricfmt.Value(latest[i])
				} else if lo == metricMissing {
					continue
				}
				rows = append(rows, metricRow{
					name:  name,
					value: value,
					min:   lo,
					max:   hi,
				})
			}
		}
	}
	if len(rows) == 0 {
		fmt.Fprintln(rt.Stderr,
			noMetricsMessage(f, window, startTime, endTime))
		return nil
	}
	if err := rt.Output.Print(rows, databaseMetricColumns); err != nil {
		return err
	}
	// After the table and on STDERR, so stdout stays a clean render and
	// a note cannot be mistaken for a metric. Collected rather than
	// printed inline because a container may carry more than one series.
	for _, n := range notes {
		fmt.Fprint(rt.Stderr, n)
	}
	return nil
}

// columnRange renders the smallest and largest numeric cell in one
// column, or "-" for a column with none, such as instance_name.
func columnRange(s api.MetricSeries, col int) (minCell, maxCell string) {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, row := range s.Values {
		if col >= len(row) {
			continue
		}
		v, ok := row[col].(float64)
		if !ok {
			continue
		}
		lo = math.Min(lo, v)
		hi = math.Max(hi, v)
	}
	if math.IsInf(lo, 1) {
		return metricMissing, metricMissing
	}
	return metricfmt.Value(lo), metricfmt.Value(hi)
}

// metricMissing fills MIN and MAX for a column with no numeric cell.
const metricMissing = "-"

// sampleCountNote says how many samples MIN and MAX cover, so a reader
// knows the table summarises a window rather than one moment. It counts
// distinct times, as singleSampleNote does, so two instances reporting
// one bucket are one sample.
func sampleCountNote(s api.MetricSeries) string {
	timeIdx := columnIndex(s.Columns, "time")
	seen := map[float64]bool{}
	for i := 0; timeIdx >= 0 && i < len(s.Values); i++ {
		if t, ok := sampleTime(s, timeIdx, i); ok {
			seen[t] = true
		}
	}
	n := len(seen)
	if n == 0 {
		n = len(s.Values)
	}
	noun := "samples"
	if n == 1 {
		noun = "sample"
	}
	return fmt.Sprintf("MIN and MAX span %d %s in the window; VALUE is "+
		"the one the time row names.\n", n, noun)
}
