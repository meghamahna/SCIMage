// aria is ARIA (Audit Risk Intelligence Advisor): a read-only reviewer that
// reads the audit_log, computes activity signals in deterministic Go, and asks
// an LLM to narrate them into a plain-English briefing.
//
// It is advisory only. Nothing it produces is written back to the store or
// consulted by the auth path — the summary is printed for a human, who decides
// what, if anything, to do about it.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/meghamahna/SCIMage/internal/aria"
	"github.com/meghamahna/SCIMage/internal/store"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "aria:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("aria", flag.ContinueOnError)
	tenantID := fs.String("tenant", "", "scope the review to one tenant (all tenants if omitted)")
	since := fs.String("since", "24h", fmt.Sprintf(`how far back to review, e.g. "24h", "7d", or a Go duration; at most "%dd"`, maxSinceDays))
	tz := fs.String("timezone", "", "IANA timezone for the business-hours check (defaults to $ARIA_TIMEZONE, then the host's local zone)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	window, err := parseSince(*since)
	if err != nil {
		return err
	}
	loc, err := resolveLocation(*tz)
	if err != nil {
		return err
	}

	dsn, err := store.DSNFromEnv()
	if err != nil {
		return err
	}

	ctx := context.Background()
	s, err := store.New(ctx, dsn)
	if err != nil {
		return err
	}
	defer s.Close()

	// Resolve the tenant name up front when the review is scoped to one, so the
	// report header can show it. An unknown id fails fast here rather than
	// returning an empty, misleading review.
	var tenantName string
	if *tenantID != "" {
		t, err := s.GetTenant(ctx, *tenantID)
		if err != nil {
			return fmt.Errorf("tenant %q: %w", *tenantID, err)
		}
		tenantName = t.Name
	}

	now := time.Now()
	entries, err := s.ListAuditEntriesSince(ctx, *tenantID, now.Add(-window))
	if err != nil {
		return err
	}

	report := aria.Detect(entries, *tenantID, now.Add(-window), now, loc)
	report.TenantName = tenantName

	// A failed count still leaves the report flagged as partial, so warn and go on.
	if err := report.MarkPartial(ctx, s); err != nil {
		fmt.Fprintln(os.Stderr, "aria: warning:", err)
	}

	// A quiet window has nothing for the model to add, so print the
	// deterministic summary and don't spend an LLM call (or even require the
	// LLM credentials).
	if !report.HasFindings() {
		fmt.Print(aria.Render(report))
		return nil
	}

	cfg, err := aria.ConfigFromEnv()
	if err != nil {
		return err
	}

	system, user := aria.BuildPrompt(report)
	summary, err := aria.NewClient(cfg).Summarize(ctx, system, user)
	if err != nil {
		return err
	}

	// The deterministic header prints on every run, above the model's findings,
	// so the tenant, window, and totals are always shown verbatim rather than
	// left to the model.
	fmt.Print(aria.Header(report))
	fmt.Println()
	fmt.Println(summary)
	return nil
}

// parseSince accepts a bare day count ("7d") alongside anything
// time.ParseDuration understands, since "how many days back" is a unit an
// operator thinks in: the same convenience scimage-admin's -expires offers.
// The window is capped at aria.MaxWindow, the widest the console offers.
func parseSince(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, errors.New("-since is required")
	}

	if days, ok := strings.CutSuffix(s, "d"); ok {
		n, err := strconv.Atoi(days)
		if err != nil || n <= 0 {
			return 0, fmt.Errorf("invalid -since %q", s)
		}
		// Checked before multiplying, so a huge count can't overflow into range.
		if n > maxSinceDays {
			return 0, sinceTooWide(s)
		}
		return time.Duration(n) * 24 * time.Hour, nil
	}

	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("invalid -since %q", s)
	}
	if d > aria.MaxWindow {
		return 0, sinceTooWide(s)
	}
	return d, nil
}

const maxSinceDays = int(aria.MaxWindow / (24 * time.Hour))

func sinceTooWide(s string) error {
	return fmt.Errorf("-since %q is longer than the %dd maximum", s, maxSinceDays)
}

// resolveLocation picks the timezone for the off-hours check: the flag, then
// $ARIA_TIMEZONE, then the host's local zone.
func resolveLocation(flagTZ string) (*time.Location, error) {
	name := strings.TrimSpace(flagTZ)
	if name == "" {
		name = strings.TrimSpace(os.Getenv("ARIA_TIMEZONE"))
	}
	if name == "" {
		return time.Local, nil
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("invalid timezone %q: %w", name, err)
	}
	return loc, nil
}
