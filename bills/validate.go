package bills

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

var paymentReference = regexp.MustCompile(`^[A-Za-z0-9 ]{1,18}$`)

func validateCreate(opts CreateOptions) error {
	if err := validateFields(UpdateOptions{
		Contact:          &opts.Contact,
		Reference:        &opts.Reference,
		PaymentReference: &opts.PaymentReference,
		DatedOn:          &opts.DatedOn,
		DueOn:            &opts.DueOn,
		RecurringEndDate: &opts.RecurringEndDate,
		RebillType:       &opts.RebillType,
		RebillFactor:     &opts.RebillFactor,
	}); err != nil {
		return err
	}
	if len(opts.BillItems) < 1 || len(opts.BillItems) > 40 {
		return fmt.Errorf("a bill requires between 1 and 40 bill items")
	}
	for i, item := range opts.BillItems {
		if err := validateNewItem(i, item); err != nil {
			return err
		}
	}
	return validateAttachment(opts.Attachment)
}

func validateAttachment(a *BillAttachment) error {
	if a == nil {
		return nil
	}
	if len(a.Data) == 0 {
		return fmt.Errorf("bill attachment data is required")
	}
	if len(a.Data) > 5_000_000 {
		return fmt.Errorf("bill attachment exceeds the 5 MB limit")
	}
	if strings.TrimSpace(a.FileName) == "" {
		return fmt.Errorf("bill attachment filename is required")
	}
	switch a.ContentType {
	case "image/png", "image/x-png", "image/jpeg", "image/jpg", "image/gif", "application/x-pdf":
		return nil
	default:
		return fmt.Errorf("unsupported bill attachment content type %q", a.ContentType)
	}
}

func validateNewItem(i int, item BillItemOptions) error {
	if strings.TrimSpace(item.Category) == "" {
		return fmt.Errorf("bill item %d: category is required", i+1)
	}
	if strings.TrimSpace(item.TotalValue) == "" && strings.TrimSpace(item.TotalValueExTax) == "" {
		return fmt.Errorf("bill item %d: total_value or total_value_ex_tax is required", i+1)
	}
	if item.Unit == "Stock" || item.StockItemURL != "" || item.StockAlteringQuantity != "" {
		if strings.TrimSpace(item.StockItemURL) == "" {
			return fmt.Errorf("bill item %d: stock_item is required for stock", i+1)
		}
		if strings.TrimSpace(item.StockAlteringQuantity) == "" {
			return fmt.Errorf("bill item %d: stock_altering_quantity is required for stock", i+1)
		}
	}
	return nil
}

func validateFields(opts UpdateOptions) error {
	if opts.Contact != nil && strings.TrimSpace(*opts.Contact) == "" {
		return fmt.Errorf("bill contact is required")
	}
	if opts.Reference != nil && strings.TrimSpace(*opts.Reference) == "" {
		return fmt.Errorf("bill reference is required")
	}
	if opts.PaymentReference != nil && *opts.PaymentReference != "" && !paymentReference.MatchString(*opts.PaymentReference) {
		return fmt.Errorf("bill payment_reference must contain at most 18 letters, numbers or spaces")
	}
	if opts.DatedOn != nil {
		if _, err := time.Parse(time.DateOnly, *opts.DatedOn); err != nil {
			return fmt.Errorf("bill dated_on must be a valid YYYY-MM-DD date")
		}
	}
	if opts.DueOn != nil {
		if _, err := time.Parse(time.DateOnly, *opts.DueOn); err != nil {
			return fmt.Errorf("bill due_on must be a valid YYYY-MM-DD date")
		}
	}
	if opts.RecurringEndDate != nil && *opts.RecurringEndDate != "" {
		if _, err := time.Parse(time.DateOnly, *opts.RecurringEndDate); err != nil {
			return fmt.Errorf("bill recurring_end_date must be a valid YYYY-MM-DD date")
		}
	}
	if opts.RebillType != nil {
		switch *opts.RebillType {
		case "", "cost":
		case "markup", "price":
			if opts.RebillFactor == nil || *opts.RebillFactor == "" {
				return fmt.Errorf("bill rebill_factor is required for %s", *opts.RebillType)
			}
		default:
			return fmt.Errorf("invalid bill rebill_type %q", *opts.RebillType)
		}
	}
	return nil
}

func validateUpdate(opts UpdateOptions) error {
	if opts.Contact == nil && opts.Reference == nil && opts.PaymentReference == nil &&
		opts.DatedOn == nil && opts.DueOn == nil && opts.Currency == nil &&
		opts.ExchangeRate == nil && opts.InputTotalValuesIncTax == nil && opts.IsPaidByHirePurchase == nil &&
		opts.ECStatus == nil && opts.Comments == nil && opts.Project == nil &&
		opts.PropertyURL == nil && opts.RebillType == nil && opts.RebillFactor == nil &&
		opts.Recurring == nil && opts.RecurringEndDate == nil && opts.Attachment == nil &&
		len(opts.BillItems) == 0 {
		return fmt.Errorf("at least one bill field or item change is required")
	}
	if err := validateFields(opts); err != nil {
		return err
	}
	if len(opts.BillItems) > 40 {
		return fmt.Errorf("a bill update accepts at most 40 bill items")
	}
	for i, item := range opts.BillItems {
		if item.URL == "" {
			if item.Destroy != 0 {
				return fmt.Errorf("bill item %d: deletion requires a URL", i+1)
			}
			if err := validateNewItem(i, BillItemOptions{
				Category:              value(item.Category),
				TotalValue:            value(item.TotalValue),
				TotalValueExTax:       value(item.TotalValueExTax),
				Unit:                  value(item.Unit),
				StockItemURL:          value(item.StockItemURL),
				StockAlteringQuantity: value(item.StockAlteringQuantity),
			}); err != nil {
				return err
			}
			continue
		}
		if strings.TrimSpace(item.URL) == "" {
			return fmt.Errorf("bill item %d: invalid URL", i+1)
		}
		onlyAction := item == (UpdateBillItemOptions{URL: item.URL, Destroy: item.Destroy})
		switch item.Destroy {
		case 0:
			if onlyAction {
				return fmt.Errorf("bill item %d: at least one change is required", i+1)
			}
			if item.Category != nil && strings.TrimSpace(*item.Category) == "" {
				return fmt.Errorf("bill item %d: category cannot be blank", i+1)
			}
		case 1:
			if !onlyAction {
				return fmt.Errorf("bill item %d: cannot edit and delete the same line", i+1)
			}
		default:
			return fmt.Errorf("bill item %d: _destroy must be 0 or 1", i+1)
		}
	}
	return validateAttachment(opts.Attachment)
}

func value(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
