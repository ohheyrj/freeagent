package journalsets

// Set is a journal set. DatedOn uses YYYY-MM-DD and is absent for opening
// balances. BankAccounts and StockItems are read-only opening balances.
type Set struct {
	URL            string           `json:"url"`
	DatedOn        string           `json:"dated_on,omitempty"`
	Description    string           `json:"description"`
	Tag            string           `json:"tag,omitempty"`
	UpdatedAt      string           `json:"updated_at"`
	JournalEntries []Entry          `json:"journal_entries"`
	BankAccounts   []OpeningBalance `json:"bank_accounts,omitempty"`
	StockItems     []OpeningBalance `json:"stock_items,omitempty"`
}

// OpeningBalance is a bank account or stock item's signed opening balance.
type OpeningBalance struct {
	URL         string `json:"url"`
	Description string `json:"description"`
	DebitValue  string `json:"debit_value"`
}

// Entry describes a journal entry. BankAccountURL is historical only.
// ContactURL is only applicable to opening balances for debtors or creditors.
type Entry struct {
	URL                   string `json:"url"`
	CategoryURL           string `json:"category"`
	Description           string `json:"description,omitempty"`
	DebitValue            string `json:"debit_value"`
	CapitalAssetTypeURL   string `json:"capital_asset_type,omitempty"`
	UserURL               string `json:"user,omitempty"`
	StockItemURL          string `json:"stock_item,omitempty"`
	StockAlteringQuantity *int   `json:"stock_altering_quantity,omitempty"`
	BankAccountURL        string `json:"bank_account,omitempty"`
	PropertyURL           string `json:"property,omitempty"`
	ContactURL            string `json:"contact,omitempty"`
}

// ListOptions filters journal sets. Empty fields are omitted.
type ListOptions struct {
	FromDate     string // YYYY-MM-DD
	ToDate       string // YYYY-MM-DD
	UpdatedSince string // ISO 8601 timestamp
	Tag          string
}

// CreateOptions describes a balanced journal set. DatedOn uses YYYY-MM-DD.
// Setting Tag prevents users from editing the set in the FreeAgent app.
type CreateOptions struct {
	DatedOn        string         `json:"dated_on"`
	Description    string         `json:"description"`
	Tag            string         `json:"tag,omitempty"`
	JournalEntries []EntryOptions `json:"journal_entries"`
}

// EntryOptions describes a new line or a change to an existing line. For a
// new entry omit URL and supply CategoryURL and a signed decimal DebitValue.
// Supply both stock fields for stock entries. For an edit, pass the entry URL
// returned by FreeAgent and only the changes. To delete, set only URL and Destroy.
type EntryOptions struct {
	URL                   string `json:"url,omitempty"`
	Destroy               bool   `json:"_destroy,omitempty"`
	CategoryURL           string `json:"category,omitempty"`
	DebitValue            string `json:"debit_value,omitempty"`
	CapitalAssetTypeURL   string `json:"capital_asset_type,omitempty"`
	UserURL               string `json:"user,omitempty"`
	StockItemURL          string `json:"stock_item,omitempty"`
	StockAlteringQuantity *int   `json:"stock_altering_quantity,omitempty"`
	PropertyURL           string `json:"property,omitempty"`
	ContactURL            string `json:"contact,omitempty"` // Opening balances only
}

// UpdateOptions describes changes to a set. Nil pointers leave fields unchanged.
// JournalEntries contains individual changes rather than a replacement list.
type UpdateOptions struct {
	DatedOn        *string        `json:"dated_on,omitempty"`
	Description    *string        `json:"description,omitempty"`
	Tag            *string        `json:"tag,omitempty"`
	JournalEntries []EntryOptions `json:"journal_entries,omitempty"`
}
