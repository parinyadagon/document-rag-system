package evaluation

import (
	"fmt"
	"io"
	"slices"
)

type Metrics struct {
	AllEvidenceFoundAtK Score    `json:"all_evidence_found_at_k"`
	CitationCoverage    Score    `json:"citation_coverage"`
	AllSourcesCited     Score    `json:"all_sources_cited"`
	MissingHandling     Score    `json:"missing_handling"`
	CrossKBLeakage      Leakage  `json:"cross_kb_leakage"`
	LatencyMS           *Latency `json:"latency_ms"`
}

type Score struct {
	Matched int      `json:"matched"`
	Total   int      `json:"total"`
	Percent *float64 `json:"percent"`
}

func score(matched, total int) Score {
	s := Score{Matched: matched, Total: total}
	if total > 0 {
		percent := 100 * float64(matched) / float64(total)
		s.Percent = &percent
	}
	return s
}

func (s Score) String() string {
	if s.Percent == nil {
		return "N/A"
	}
	return fmt.Sprintf("%d/%d (%.1f%%)", s.Matched, s.Total, *s.Percent)
}

type Leakage struct {
	Checked   int `json:"checked"`
	Questions int `json:"questions"`
	Retrieval int `json:"retrieval"`
	Citations int `json:"citations"`
}

type Latency struct {
	Samples int     `json:"samples"`
	Mean    float64 `json:"mean"`
	P95     int64   `json:"p95"`
}

func summarize(rows []Result) Metrics {
	var eligible, retrieved, citedAll, expectedSources, citedSources, handled int
	var leaks Leakage
	var durations []int64
	var elapsed int64
	for _, row := range rows {
		// Failed attempts stay in the denominators. An unattempted question has no row.
		n := len(row.ExpectedSources)
		if n > 0 {
			eligible++
			expectedSources += n
		}
		check := row.Comparison
		if row.Error == outOfScope {
			// The service rejected the search before passing any evidence to the model.
			leaks.Checked++
			leaks.Questions++
			leaks.Retrieval++
			continue
		}
		if check == nil {
			continue
		}
		leaks.Checked++
		if check.RetrievalLeak || check.CitationLeak {
			leaks.Questions++
		}
		if check.RetrievalLeak {
			leaks.Retrieval++
		}
		if check.CitationLeak {
			leaks.Citations++
		}
		if n > 0 && len(check.NotRetrieved) == 0 {
			retrieved++
		}
		if row.Error != "" {
			continue
		}
		if n > 0 && len(check.NotCited) == 0 {
			citedAll++
		}
		citedSources += n - len(check.NotCited)
		if check.MissingHandlingMatches {
			handled++
		}
		durations = append(durations, row.LatencyMS)
		elapsed += row.LatencyMS
	}
	m := Metrics{
		AllEvidenceFoundAtK: score(retrieved, eligible),
		CitationCoverage:    score(citedSources, expectedSources),
		AllSourcesCited:     score(citedAll, eligible),
		MissingHandling:     score(handled, len(rows)),
		CrossKBLeakage:      leaks,
	}
	if n := len(durations); n > 0 {
		slices.Sort(durations)
		m.LatencyMS = &Latency{
			Samples: n,
			Mean:    float64(elapsed) / float64(n),
			P95:     durations[(95*n-1)/100], // nearest rank, converted to a zero-based index
		}
	}
	return m
}

func (m Metrics) print(out io.Writer, k int) {
	fmt.Fprintf(out, "\nAll evidence found @%d  %s\n", k, m.AllEvidenceFoundAtK)
	fmt.Fprintf(out, "Citation coverage      %s (sources)\n", m.CitationCoverage)
	fmt.Fprintf(out, "All sources cited      %s (questions)\n", m.AllSourcesCited)
	fmt.Fprintf(out, "Missing handling       %s (answer and missing fields)\n", m.MissingHandling)
	l := m.CrossKBLeakage
	if l.Checked == 0 {
		fmt.Fprintln(out, "Cross-KB leakage       N/A")
	} else {
		fmt.Fprintf(out, "Cross-KB leakage       %d/%d checked (retrieval %d, citations %d)\n", l.Questions, l.Checked, l.Retrieval, l.Citations)
	}
	if d := m.LatencyMS; d != nil {
		fmt.Fprintf(out, "Ask latency            mean %.1f ms, p95 %d ms (%d completed)\n", d.Mean, d.P95, d.Samples)
	} else {
		fmt.Fprintln(out, "Ask latency            N/A")
	}
}
