# freeagent

![CI](https://github.com/ohheyrj/freeagent/actions/workflows/ci.yml/badge.svg)

A command-line interface for the [FreeAgent](https://www.freeagent.com) API.
Built around the resources I use day-to-day — listing projects, tasks and
users, plus full CRUD for timeslips. Not affiliated with FreeAgent.

See [API coverage](COVERAGE.md) for the endpoints supported by the SDK and CLI.

## Install

```bash
go install github.com/ohheyrj/freeagent@latest
```

The `freeagent` binary lands in `$(go env GOPATH)/bin`. Make sure that's on
your `PATH`.

Or build from source:

```bash
git clone https://github.com/ohheyrj/freeagent.git
cd freeagent
go install
```

## One-time setup

1. **Register an OAuth app** in the FreeAgent dev dashboard
   ([production](https://dev.freeagent.com) or
   [sandbox](https://api.sandbox.freeagent.com)) and add
   `http://localhost:8080/callback` as a redirect URI.

2. **Export your credentials.** The CLI reads these from the environment:

   ```bash
   export FREEAGENT_CLIENT_ID="your-client-id"
   export FREEAGENT_CLIENT_SECRET="your-client-secret"
   ```

   Optionally point at sandbox (defaults to production):

   ```bash
   export FREEAGENT_BASE_URL="https://api.sandbox.freeagent.com/v2"
   ```

   `direnv` works well for per-directory environments.

3. **Authenticate.** One command opens your browser, runs the OAuth flow, and
   caches the tokens locally:

   ```bash
   freeagent auth login
   ```

   Tokens are cached per environment in your OS cache dir (`~/Library/Caches/freeagent/`
   on macOS, `~/.cache/freeagent/` on Linux). You won't need to do this again
   until the refresh token actually expires.

## Using the Go SDK

From your Go module, install the latest tagged SDK release with:

```sh
go get github.com/ohheyrj/freeagent@latest
```

The SDK methods below describe the current source tree. A tagged release may
not include methods added since that release. See the
[published Go package docs](https://pkg.go.dev/github.com/ohheyrj/freeagent)
for the API available in your version.

The SDK does not read environment variables or the CLI cache. Pass a
`freeagent.Config` to `NewClient` instead of calling `NewClient()` without arguments.
This example reads an access token in the application and lists users:

```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/ohheyrj/freeagent"
	"github.com/ohheyrj/freeagent/users"
)

func main() {
	client, err := freeagent.NewClient(freeagent.Config{
		AccessToken: os.Getenv("FREEAGENT_ACCESS_TOKEN"),
	})
	if err != nil {
		log.Fatal(err)
	}
	people, err := users.List(client)
	if err != nil {
		log.Fatal(err)
	}
	for _, user := range people {
		fmt.Println(user.FirstName, user.LastName)
	}
}
```

For OAuth, set `ClientID` and `ClientSecret` on the config and call
`tokens, err := freeagent.ExchangeAuthorizationCode(cfg, code, redirectURI)`.
This replaces `ExchangeAndSaveAuthorizationCode`. Save the returned tokens in
your application, then set `cfg.AccessToken` and `cfg.RefreshToken` before
calling `freeagent.NewClient(cfg)`.

With refresh credentials the client retries once after a 401. Set `cfg.TokenStore`
to an implementation of `Save(freeagent.Tokens) error` to persist rotated tokens.
Otherwise updates stay in memory. A save failure returns an error without retrying;
the updated tokens remain on the client. Serialize requests sharing a client.

Set `cfg.BaseURL` to `https://api.sandbox.freeagent.com/v2` for sandbox use.
Build links with `client.ResourceURL("/users/123")` instead of the old global
`freeagent.BaseURL`. An optional `cfg.HTTPClient` controls transport and timeout;
the default timeout is 30 seconds.

Use `ListProjects(view)` to filter by project status, `ListTasks(projectID)`
to list tasks for a project, and `timeslips.List(client, opts)` to filter time entries
by view, user, project, task, or date range. Your editor shows the accepted
values in the method and options documentation.

Use `GetProject(id)` to fetch a single project, including its contact URL and
currency. Pass the internal numeric project ID, not the full project URL.

Use `timeslips.Create(client, opts)` to log time. Set `DatedOn` in `YYYY-MM-DD`
format and pass `Hours` as a decimal string, such as `"1.5"`.
Use `timeslips.Update(client, id, opts)` to change an existing entry: leave fields
`nil` to keep them unchanged, or pass a pointer to an empty string to
clear the comment. `timeslips.Delete(client, id)` deletes an entry without prompting.

Use `GetContact(id)` to look up a contact by the internal numeric ID at the
end of its resource URL. Use `ListContacts(opts)` to list contacts with automatic
pagination. Pass `freeagent.ListContactsOptions{}` for active contacts or set
`View: "all"` to include hidden contacts. Both methods return names and resource
URLs; there is no contacts CLI command.

Use `invoices.List(client, opts)` to list invoices with automatic pagination. Pass
`invoices.ListOptions{}` to list all invoices, or set `View` to filter
(for example, `invoices.ListOptions{View: "overdue"}`).

Use `invoices.Get(client, id)` to fetch invoice details and line items. Pass the internal
numeric ID from the invoice URL, not the invoice reference. For example, if a
`Timeslip.InvoiceURL` ends in `/invoices/17`, call `invoices.Get(client, "17")`.
Monetary values are returned as decimal strings.

Use `invoices.GetPDF(client, "42")` with the internal invoice ID, not the invoice
reference or URL. The SDK decodes FreeAgent's base64 response and returns raw
PDF bytes (`[]byte`) ready to save or display. Missing or empty PDF content
returns an error. This operation is SDK-only.

Use `invoices.Create(client, opts)` with `invoices.CreateOptions` to create a
draft invoice. Set `Contact` to the contact's resource URL, `DatedOn` to a
`YYYY-MM-DD` date, and `PaymentTermsInDays` to the number of days (`0` means due
on receipt). For a project invoice, set `Project` to its resource URL and
`IncludeTimeslips` to the desired FreeAgent grouping value, such as
`billed_grouped_by_single_timeslip`. The SDK does not apply the CLI's defaults
or provide a dry run. It returns the created invoice's fields as a
`map[string]any`, without the outer `invoice` wrapper. If the response omits
`url`, the SDK uses the `Location` header when available.

For a draft with custom lines, set `InvoiceItems` without a project:

```go
invoice, err := invoices.Create(client, invoices.CreateOptions{
    Contact: contactURL, DatedOn: "2026-12-17", PaymentTermsInDays: 30,
    InvoiceItems: []invoices.InvoiceItem{
        {Description: "Consulting", ItemType: "Days", Quantity: "2", Price: "500.00"},
    },
})
```

Each line needs a description. Supply a price for non-time-based lines
other than comments, and a `StockItemURL` for stock. The SDK checks these
fields, the contact, dates and non-negative payment terms before posting.
For optional payment methods, use a pointer to `false` to explicitly disable
one, or leave it `nil` to omit it.

Use `ListBankAccounts(view)` to list bank accounts. Pass `""` for
FreeAgent’s default view, or use `standard_bank_accounts`,
`credit_card_accounts`, or `paypal_accounts` to filter by account type.

Use `ListBankTransactions(opts)` to list transactions for a bank account.
Set `AccountID` in `freeagent.ListBankTransactionsOptions` and optionally
set `View`, `FromDate`, or `ToDate`. Dates use `YYYY-MM-DD`.
Use `GetBankTransaction(id)` to fetch one transaction by its internal ID,
including its date, amount, and unexplained amount. When FreeAgent includes
nested explanations, `BankTransaction.Explanations` exposes their individual
`MarkedForReview` flags.

Use `ListBankTransactionExplanations(accountID)` to list explanations for a
bank account with automatic pagination. Each explanation includes its own URL,
the bank transaction URL, and the category and attachment URLs when available.
Use `FetchAttachmentMap(accountID)` if you only need to know which transaction
URLs have an attachment on an explanation.

Use `CreateBankTransactionExplanation(opts)` to categorize an existing bank
transaction. Set `BankTransactionURL` and `CategoryURL` to their full resource
URLs, `DatedOn` to the transaction date (`YYYY-MM-DD`), `GrossValue` to a signed
decimal string in the account's currency, and `Description` to the explanation
text. This SDK method sends a POST directly; it does not support dry runs.

Use `ApproveBankTransactionExplanation(explanationID)` to approve a suggested
explanation. Pass the internal numeric explanation ID, not the bank transaction
ID or the full explanation URL. This SDK-only method sends a PUT that clears
`marked_for_review` and returns an error if the request fails.

Use `UpdateBankTransactionExplanation(explanationID, opts)` to change the
category or description. Set at least one field in
`freeagent.UpdateBankTransactionExplanationOptions`. A `nil` field is omitted;
for `CategoryURL`, pass a pointer to the full category resource URL. A pointer
to an empty description sends an explicit empty string.

Use `DeleteBankTransactionExplanation(explanationID)` to remove an explanation
without deleting the underlying bank transaction. Both methods take the
internal numeric explanation ID and have no CLI command.

Use `ListBankTransactionExplanationAttachments(explanationID)` to get the
attachment URL, filename, content type, size in bytes, and description for
one explanation. Pass the internal explanation ID, not the bank transaction
ID. This method returns metadata without downloading files.

Use `CreateBankTransactionExplanationAttachment(explanationID, opts)` to upload
one file. Set `Data` to raw file bytes (the SDK base64-encodes them), `FileName`
to the filename, and `ContentType` to the MIME type. `Description` is optional.
The method returns the explanation's full attachment list, not just the new file.

Use `GetAttachment(attachmentID)` to fetch one file's metadata and temporary
download URLs. It does not download the file or verify which explanation owns
it. To download the original file, call `GetAttachmentContent(attachmentID)`
directly. It fetches a fresh temporary URL and returns the raw bytes (`[]byte`).
The SDK rejects files larger than 20 MiB rather than returning a truncated file.

Use `DeleteBankTransactionExplanationAttachment(explanationID, attachmentID)`
to remove just one file from an explanation. Pass internal numeric IDs, not
resource URLs. Upload, single-file lookup, download, and deletion are SDK-only.

Use `expenses.List(client, expenses.ListOptions{})` to fetch all pages of
FreeAgent's default expense view. Set `View` to `recent` or `recurring`,
`FromDate` and `ToDate` to `YYYY-MM-DD` dates, `UpdatedSince` to an ISO 8601
timestamp, or `ProjectID` to an internal numeric project ID. `expenses.Get(client, "42")`
fetches one expense by ID, including receipt metadata when available.

Use `expenses.Create` to submit a new expense. For example, given a configured
client and the full resource URLs for the user and category:

```go
expense, err := expenses.Create(client, expenses.CreateOptions{
    ExpenseFields: expenses.ExpenseFields{
        UserURL:     userURL,
        Category:    categoryURL,
        DatedOn:     "2026-12-01",
        Description: "Train ticket",
        GrossValue:  "-25.00",
    },
})
```

To include a receipt, set `Attachment` to a `*expenses.ExpenseAttachment`
with `FileName`, `ContentType`, and raw `Data` (up to 5,000,000 bytes before
base64 encoding). Supported types are `image/png`, `image/x-png`, `image/jpeg`,
`image/jpg`, `image/gif`, and `application/x-pdf`. To link an existing file,
set `FileURL` instead. Expense operations are SDK-only.

Use `ListCategories(opts)` to fetch the company's accounting categories, grouped
into admin expenses, cost of sales, income, and general. Pass
`freeagent.ListCategoriesOptions{}` for the default list, or set
`IncludeSubAccounts: true` to show subaccounts instead of their parent accounts
where available. Use the category's `URL`, not its `NominalCode`, when referencing
it in a bank transaction explanation.

Use `GetCurrentUser()` to look up the authenticated user's name and resource
URL. Use `ListCurrentUserSelfAssessmentReturns()` or
`GetCurrentUserSelfAssessmentReturn(periodEndsOn)` to read that user's Income
Tax (Self Assessment) returns. Pass the period-end date in `YYYY-MM-DD` format
for a single return. Payments retain their signed decimal amounts as strings.

Use `ListCorpTaxReturns()` to list the company's Corporation Tax returns, or
`GetCorpTaxReturn(periodEndsOn)` to fetch one by its `YYYY-MM-DD` period-end date.
The results include filing and payment details. Amounts are decimal strings.

Use `ListVATReturns()` to read VAT return summaries, including filing status
and payment or refund details. Use `GetVATReturn(periodEndsOn)` to fetch a single
return and its breakdown, passing the period-end date in `YYYY-MM-DD` format.
Amounts are returned as decimal strings.

The following company and accounting reports are SDK-only:

- `GetCompanyInfo()` fetches the authenticated company's details, including
  annual accounting periods and tax registration settings.
- `ListBusinessCategories()` returns business category names, not the accounting
  categories returned by `ListCategories`.
- `GetTaxTimeline()` lists upcoming deadlines and payments. It requires
  FreeAgent's Tax, Accounting and Users access level. A missing `AmountDue` is
  `nil`, distinct from a zero amount.
- `GetProfitAndLossSummary()` returns totals and deductions for the current
  accounting year to date.
- `GetTrialBalanceSummary(opts)` returns account totals. Pass
  `freeagent.TrialBalanceSummaryOptions{}` for the default dates, set `ToDate`
  alone, or set both `FromDate` and `ToDate`. Dates use `YYYY-MM-DD`.
- `GetBalanceSheet(opts)` returns assets, liabilities, and owners' equity. Pass
  `freeagent.GetBalanceSheetInput{}` for the default date or set `AsAtDate` in
  `YYYY-MM-DD` format. Amounts use `json.Number` to preserve precision.

## Commands

```
freeagent <resource> <verb> [flags]
```

Every list command supports `--json` for machine-readable output.

### Projects

```bash
freeagent projects list
freeagent projects list --view=active   # active | completed | cancelled | hidden
freeagent projects list --json | jq '.[].name'
```

### Tasks

```bash
freeagent tasks list
freeagent tasks list --project=42       # filter to a specific project
```

### Users

```bash
freeagent users list
```

### Timeslips

```bash
# Read
freeagent timeslips list
freeagent timeslips list --from=2026-01-01 --to=2026-01-31
freeagent timeslips list --user=12 --project=42

# Write
freeagent timeslips add --user=12 --project=42 --task=3 --hours=2
freeagent timeslips add --user=12 --project=42 --task=3 --hours=1.5 \
                       --date=2026-05-09 --comment="planning meeting"

# Update
freeagent timeslips update 12345 --hours=3
freeagent timeslips update 12345 --comment="moved to next week" --date=2026-05-12

# Delete (prompts for confirmation)
freeagent timeslips delete 12345
freeagent timeslips delete 12345 --yes   # skip prompt, for scripts
```

Timeslip lists include an **Invoice ID** column showing the invoice linked by
FreeAgent's `billed_on_invoice` field, or a blank if no link is returned.
The ID is FreeAgent's internal invoice ID, not the invoice reference (such as
`056`). JSON timeslip output includes `invoice_id` and `invoice_url`.

### Bank transaction explanations

```bash
freeagent bank-accounts explanations --account=17
freeagent bank-accounts explanations --account=17 --json
```

Pass the bank account ID from `freeagent bank-accounts list`. The table shows
explanation and transaction IDs, the category code when present, and whether
there is an attachment. JSON retains the full resource URLs. The command does
not modify explanations or download attachments.

To see which files are attached, use the **Explanation ID** from the list,
not the **Transaction ID**:

```bash
freeagent bank-accounts explanation-attachments --explanation=31
freeagent bank-accounts explanation-attachments --explanation=31 --json
```

The table shows the filename, content type, size in bytes, and description.
JSON also includes each attachment's resource URL. The command does not
download files.

#### Explain an existing payment

Use `bank-accounts transactions --account=17 --view=unexplained` to find the
transaction ID. Use `categories list --group=admin_expenses`
to look up the nominal code. For example, preview an explanation in sandbox:

```bash
FREEAGENT_BASE_URL=https://api.sandbox.freeagent.com/v2 \
  freeagent bank-accounts explain --transaction=23 --category=269 \
    --description='Sandbox software subscription' --dry-run
```

Pass the transaction ID, not the bank account or explanation ID. The command
fetches the date and amount from FreeAgent; `--date` and `--amount` are no
longer accepted. It resolves the nominal code against the default category
list and only accepts fully unexplained outgoing payments. `--dry-run` makes
both lookups and prints the request JSON without sending a POST. Omit
`--dry-run` to create the explanation and print its URL. Transfers, invoice
matching, and attaching files are not supported by this command.

#### Seed a sandbox payment

To import a test payment without creating an explanation, use Bash, `jq`, and
`curl`. Log in to the sandbox first and use a sandbox bank account ID:

```bash
export FREEAGENT_BASE_URL=https://api.sandbox.freeagent.com/v2
freeagent auth login
freeagent bank-accounts list
bash scripts/seed-sandbox.sh 17          # preview only
bash scripts/seed-sandbox.sh --apply 17  # upload to sandbox account 17
```

Pass an optional `YYYY-MM-DD` after the account ID to override today's UTC date.
The script uses the sandbox CLI token cache or `FREEAGENT_SANDBOX_ACCESS_TOKEN`.
It does not refresh expired tokens. A successful upload is not a guarantee that
FreeAgent imported the payment; use the printed command to check the account.
Each upload uses a new reference, so rerunning can create another test payment.

### Categories

```bash
freeagent categories list
freeagent categories list --group=income
freeagent categories list --group=general --sub-accounts
freeagent categories list --group=admin_expenses --json
```

`--group` accepts `all` (default), `admin_expenses`, `cost_of_sales`, `income`,
and `general`. The CLI filters the results locally. `--sub-accounts` shows
subaccounts instead of their parent accounts where available.

Table output shows the group, nominal code, and description. JSON output keeps
the four group keys and includes category URLs; with `--group`, unselected
groups are `null`.

### Invoices

List invoices in a table or as JSON:

```bash
freeagent invoices list
freeagent invoices list --view=draft
freeagent invoices list --view=overdue --json
freeagent invoices list --view=last_3_months
```

The default view is `all`. Other views are `recent_open_or_overdue`, `open`,
`overdue`, `open_or_overdue`, `draft`, `paid`, `scheduled_to_email`,
`thank_you_emails`, `reminder_emails`, and `last_N_months` (replace `N` with a
positive integer). Both output formats include the internal invoice ID, invoice
reference, status, due date, total, outstanding balance, and currency.

Create a draft invoice from a project's unbilled timeslips. The command uses
the project's contact and currency, groups timeslips onto one line, and defaults
to today's date and 30-day payment terms. Expenses and estimates are excluded.
FreeAgent assigns the next invoice reference. The command does not send invoices.

```bash
# Find the project ID
freeagent projects list

# Preview the request (fetches project details, creates nothing)
freeagent invoices create --project=42 --date=2026-11-01 --dry-run

# Create the draft
freeagent invoices create --project=42 --date=2026-11-01

# Override terms or group timeslips by task
freeagent invoices create --project=42 --payment-terms=14 --include-timeslips=task --json
```

`invoices add` is an alias for `invoices create`. Optional flags include
`--currency=GBP`, `--reference=056`, and `--comments="Additional invoice text"`.
Timeslip grouping options are `single`, `separate`, `task`, and `date`.
`--payment-terms=0` means due on receipt.

**The invoice date does not filter timeslips.** The command delegates selection
of unbilled timeslips to FreeAgent; it does not implement a billing date range.
Inspect the resulting draft before sending it.

### Self Assessment returns

```bash
freeagent self-assessment-returns list
freeagent self-assessment-returns get 2024-04-05
freeagent self-assessment-returns get 2024-04-05 --json
```

Both commands are read-only and use the authenticated user. Pass the period-end
date from `list` to `get`. The table shows the tax period, filing status and due
date, and each payment's label, amount, due date, and status when available.
Both commands support `--json`, which keeps payments grouped under their return.

### Corporation Tax returns

```bash
freeagent corporation-tax-returns list
freeagent corporation-tax-returns list --json
freeagent corporation-tax-returns get 2023-12-31
freeagent corporation-tax-returns get 2023-12-31 --json
```

Use the period-end date from `list` to look up a specific return. The table
shows the period, filing due date and status, amount due, and payment due date
and status. JSON includes filing timestamps and references when returned by
FreeAgent. Both commands are read-only.

### VAT returns

```bash
freeagent vat-returns list
freeagent vat-returns list --json
freeagent vat-returns get 2023-07-31
freeagent vat-returns get 2023-07-31 --json
```

The table shows each return's period, filing status and due date, and any
payments or refunds. JSON keeps payments grouped under their return and includes
filing references when available. For `get`, use the period-end date from
`list`. The command shows the same filing and payment summary, followed by the
VAT box numbers, descriptions, and values when a breakdown is available;
`--json` includes the full return. Neither command files returns or makes payments.

### Shell completion

Cobra generates completion scripts for all commands and flags:

```bash
freeagent completion zsh > ~/.zsh/completions/_freeagent
freeagent completion bash > /etc/bash_completion.d/freeagent
```

## CLI environment variables

| Variable | Required | Purpose |
|----------|----------|---------|
| `FREEAGENT_CLIENT_ID` | yes | OAuth app client ID |
| `FREEAGENT_CLIENT_SECRET` | yes | OAuth app client secret |
| `FREEAGENT_BASE_URL` | no | API base URL (defaults to production) |
| `FREEAGENT_ACCESS_TOKEN` | no | Seed access token (cache takes precedence) |
| `FREEAGENT_REFRESH_TOKEN` | no | Seed refresh token (cache takes precedence) |

`FREEAGENT_ACCESS_TOKEN` and `FREEAGENT_REFRESH_TOKEN` are only used as a seed
on first run — after `auth login`, the cache supersedes them.

## CLI notes

- **Pagination** is automatic. List commands fetch every page transparently using
  `X-Total-Count` from the API; you don't need to ask.
- **Token rotation** is handled automatically. FreeAgent rotates refresh tokens;
  the cache keeps up so you don't lose access silently.
- **Environment safety.** When `FREEAGENT_BASE_URL` is set to anything other
  than production, the CLI prints `Using FreeAgent API: <url>` to stderr on every
  command. Production stays silent.
- **Resetting auth.** Delete the cache file (e.g. `rm ~/Library/Caches/freeagent/tokens-*.json`)
  and run `freeagent auth login` again.

## Releasing

The [Release workflow](.github/workflows/release.yml) runs on pushes to `main`.
Release Please opens or updates a release PR based on Conventional Commits
(`feat:` for features, `fix:` for fixes). If you squash-merge, use a conventional
PR title so the resulting commit keeps that prefix.

To release, **merge the release PR**. Release Please creates the version tag and
GitHub release with changelog notes. In the same workflow run, GoReleaser tests
the tagged commit, uploads CLI archives and checksums, and updates
`ohheyrj/homebrew-tap`. The tag also versions the Go SDK. No manual tagging or
separate SDK publishing step is needed.

GitHub repository setup:

- Under **Settings → Actions → General**, allow GitHub Actions to create pull
  requests if using the default `GITHUB_TOKEN`. If release PRs need to trigger
  CI without approval, set `RELEASE_PLEASE_TOKEN` to a fine-grained token with
  write access to this repository's contents, pull requests, and issues.
- Set `HOMEBREW_TAP_GITHUB_TOKEN` to a token with write access to the contents of
  `ohheyrj/homebrew-tap`.

To preview CLI artifacts locally without publishing, use GoReleaser v2:

```sh
goreleaser check
goreleaser release --snapshot --clean
```
