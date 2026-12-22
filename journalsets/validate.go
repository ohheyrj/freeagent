package journalsets

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"
)

func checkDate(field, date string) error {
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return fmt.Errorf("invalid %s %q: must be a valid YYYY-MM-DD date", field, date)
	}
	return nil
}

func validateCreate(opts CreateOptions) error {
	if err := checkDate("dated_on", opts.DatedOn); err != nil {
		return err
	}
	if strings.TrimSpace(opts.Description) == "" {
		return fmt.Errorf("journal set description is required")
	}
	if len(opts.JournalEntries) == 0 {
		return fmt.Errorf("journal entries are required")
	}
	var total big.Rat
	for i, e := range opts.JournalEntries {
		if e.URL != "" || e.Destroy || e.ContactURL != "" {
			return fmt.Errorf("journal entry %d: url, _destroy and contact are not valid for a new journal set", i+1)
		}
		amount, err := validateEntry(e)
		if err != nil {
			return fmt.Errorf("journal entry %d: %w", i+1, err)
		}
		total.Add(&total, amount)
	}
	if total.Sign() != 0 {
		return fmt.Errorf("journal entry debit values must sum to zero")
	}
	return nil
}

func validateUpdate(opts UpdateOptions) error {
	if opts.DatedOn == nil && opts.Description == nil && opts.Tag == nil && len(opts.JournalEntries) == 0 {
		return fmt.Errorf("at least one journal set change is required")
	}
	if opts.DatedOn != nil {
		if err := checkDate("dated_on", *opts.DatedOn); err != nil {
			return err
		}
	}
	if opts.Description != nil && strings.TrimSpace(*opts.Description) == "" {
		return fmt.Errorf("journal set description cannot be blank")
	}
	for i, e := range opts.JournalEntries {
		if _, err := validateEntry(e); err != nil {
			return fmt.Errorf("journal entry %d: %w", i+1, err)
		}
	}
	return nil
}

// Rat.SetString also accepts fractions and exponents, which are not decimal amounts.
var decimal = regexp.MustCompile(`^[+-]?[0-9]+(\.[0-9]+)?$`)

func validateEntry(e EntryOptions) (*big.Rat, error) {
	if e.Destroy {
		if strings.TrimSpace(e.URL) == "" || e != (EntryOptions{URL: e.URL, Destroy: true}) {
			return nil, fmt.Errorf("deletion requires only an entry URL and _destroy")
		}
		return nil, nil
	}
	if e.URL == "" {
		if strings.TrimSpace(e.CategoryURL) == "" {
			return nil, fmt.Errorf("category is required")
		}
		if (e.StockItemURL != "") != (e.StockAlteringQuantity != nil) {
			return nil, fmt.Errorf("stock_item and stock_altering_quantity must be supplied together")
		}
	} else {
		if strings.TrimSpace(e.URL) == "" || e == (EntryOptions{URL: e.URL}) {
			return nil, fmt.Errorf("an edit requires an entry URL and a change")
		}
		if e.DebitValue == "" {
			return nil, nil
		}
	}
	if !decimal.MatchString(e.DebitValue) {
		return nil, fmt.Errorf("debit_value must be a signed decimal amount")
	}
	amount, _ := new(big.Rat).SetString(e.DebitValue)
	return amount, nil
}
