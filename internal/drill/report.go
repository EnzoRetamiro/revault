// Package drill coordinates recovery, validation and reporting.
package drill

import (
	"fmt"
	"io"
	"time"

	"github.com/EnzoRetamiro/revault/internal/validation"
)

type Failure struct {
	Category string `json:"category"`
	Stage    string `json:"stage"`
	Message  string `json:"message"`
}

type Measurements struct {
	Provision  *float64 `json:"provision_ms"`
	Restore    *float64 `json:"restore_ms"`
	Validation *float64 `json:"validation_ms"`
	Recovery   *float64 `json:"recovery_ms"`
	Cleanup    *float64 `json:"cleanup_ms"`
	Total      float64  `json:"total_ms"`
}

type Archive struct {
	Bytes      int64     `json:"bytes"`
	CapturedAt time.Time `json:"captured_at"`
	AgeSource  string    `json:"age_source"`
	AgeMS      float64   `json:"age_ms"`
}

type Report struct {
	Version    int                 `json:"report_version"`
	ID         string              `json:"drill_id,omitempty"`
	Scenario   string              `json:"scenario,omitempty"`
	Orders     int                 `json:"orders,omitempty"`
	Start      time.Time           `json:"started_at"`
	ExitCode   int                 `json:"exit_code"`
	Backup     *Archive            `json:"backup"`
	RTO        string              `json:"rto,omitempty"`
	RPO        string              `json:"rpo,omitempty"`
	Timings    Measurements        `json:"timings"`
	Restored   bool                `json:"restore_succeeded"`
	Cleaned    string              `json:"cleanup"`
	Checks     []validation.Result `json:"checks"`
	Passed     int                 `json:"passed"`
	Failed     int                 `json:"failed"`
	Violations []string            `json:"violations"`
	Failures   []Failure           `json:"failures"`
}

func NewReport() Report {
	return Report{Version: 1, Start: time.Now().UTC(), Cleaned: "not_required", Checks: []validation.Result{}, Violations: []string{}, Failures: []Failure{}}
}

func (r *Report) Fail(code int, category, stage, msg string) {
	r.Failures = append(r.Failures, Failure{category, stage, msg})
	// Failed cleanup takes precedence over any previous result.
	if r.ExitCode <= 1 || code == 6 {
		r.ExitCode = code
	}
}

func (r *Report) objective(name string, elapsed, limit time.Duration) {
	if elapsed > limit {
		r.Violations = append(r.Violations, name)
		r.Fail(1, "objective", name, "measured interval exceeds the configured objective")
	}
}

func ms(d time.Duration) float64        { return float64(d) / float64(time.Millisecond) }
func measured(d time.Duration) *float64 { m := ms(d); return &m }

func display(m *float64) string {
	if m == nil {
		return "n/a"
	}
	return fmt.Sprintf("%.3f s", *m/1000)
}

func (r Report) Print(w io.Writer) {
	verdict := "PASS"
	if r.ExitCode != 0 {
		verdict = "FAIL"
	}
	fmt.Fprintf(w, "ReVault  %s  |  %d passed, %d failed  |  exit %d\n", verdict, r.Passed, r.Failed, r.ExitCode)
	if r.Scenario != "" {
		fmt.Fprintf(w, "Demo     %s, %d orders\n", r.Scenario, r.Orders)
	}
	if r.ID != "" {
		fmt.Fprintf(w, "Drill    %s\n", r.ID)
	}
	if b := r.Backup; b != nil {
		fmt.Fprintf(w, "Archive  %d bytes  |  age %s (%s)  |  RPO proxy target %s\n", b.Bytes, time.Duration(b.AgeMS*1e6).Round(time.Millisecond), b.AgeSource, r.RPO)
		t := r.Timings
		fmt.Fprintf(w, "Stages   provision %s  |  restore %s  |  validation %s\n", display(t.Provision), display(t.Restore), display(t.Validation))
		fmt.Fprintf(w, "Recovery %s  |  database drill RTO target %s  |  restored %t\n", display(t.Recovery), r.RTO, r.Restored)
		fmt.Fprintf(w, "Total    %s  |  cleanup %s (%s)\n", display(&t.Total), r.Cleaned, display(t.Cleanup))
	}
	for _, c := range r.Checks {
		label := "PASS"
		if !c.Passed {
			label = "FAIL"
		}
		fmt.Fprintf(w, "  %-4s  %-38s  %s\n", label, c.Name, c.Detail)
	}
	for _, f := range r.Failures {
		fmt.Fprintf(w, "  ! %s [%s] %s\n", f.Category, f.Stage, f.Message)
	}
}
