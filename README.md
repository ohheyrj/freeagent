# FreeAgent Go SDK

[![CI](https://github.com/ohheyrj/go-freeagent/actions/workflows/ci.yml/badge.svg)](https://github.com/ohheyrj/go-freeagent/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/ohheyrj/go-freeagent.svg)](https://pkg.go.dev/github.com/ohheyrj/go-freeagent)

A Go client for the [FreeAgent API](https://dev.freeagent.com/docs). It uses only
Go’s standard library. This is an independent project, not affiliated with FreeAgent.

The root package handles authentication, HTTP requests and pagination. Import the
resource packages you need and pass them a client. See [API coverage](COVERAGE.md)
for the supported endpoints and their Go functions.

## Install

Requires Go 1.27.5 or later. From a Go module, run:

```sh
go get github.com/ohheyrj/go-freeagent@latest
```

The repository and module have been renamed. Until the first release with the
new module path, replace `@latest` with `@` followed by a published commit hash
that includes the rename. Older tags still declare the old module path.

To migrate an existing application, replace the `github.com/ohheyrj/freeagent`
prefix in all SDK imports with `github.com/ohheyrj/go-freeagent`, install the
new module and run `go mod tidy`. The root package name remains `freeagent`,
so calls such as `freeagent.NewClient` stay the same.

## Quick start

This program lists active projects. The application reads the access token from
its environment; the SDK does not read environment variables or a local token cache.
Use a production token for the default API or set `Config.BaseURL` to match your sandbox.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/projects"
)

func main() {
	client, err := freeagent.NewClient(freeagent.Config{
		AccessToken: os.Getenv("FREEAGENT_ACCESS_TOKEN"),
	})
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	active, err := projects.List(ctx, client, "active")
	if err != nil {
		log.Fatal(err)
	}
	for _, project := range active {
		fmt.Println(project.Name)
	}
}
```

## Authentication

Use an access token alone if your application handles refresh. A `401` then
returns an error without a second request. For automatic refresh, supply
`ClientID`, `ClientSecret` and `RefreshToken` as well as `AccessToken`.

### Exchange an authorization code

Register an application and follow [FreeAgent’s OAuth flow](https://dev.freeagent.com/docs/oauth).
Your application handles browser authorization and the callback. Use the same
redirect URI and API environment for the exchange. The following helper assumes
`cfg` contains the client ID, secret and a non-nil token store.

```go
func connect(ctx context.Context, cfg freeagent.Config, code, redirectURI string) (*freeagent.Client, error) {
	tokens, err := freeagent.ExchangeAuthorizationCode(ctx, cfg, code, redirectURI)
	if err != nil {
		return nil, err
	}
	if err := cfg.TokenStore.Save(ctx, tokens); err != nil {
		return nil, err
	}
	cfg.AccessToken = tokens.AccessToken
	cfg.RefreshToken = tokens.RefreshToken
	return freeagent.NewClient(cfg)
}
```

### Keep refreshed tokens

`ExchangeAuthorizationCode` returns tokens without saving them. After initial
login, load them from your application’s storage when building a client.
To persist subsequent refreshes, implement `TokenStore` with a
`Save(context.Context, freeagent.Tokens) error` method. Store both credentials securely, scoped
to the account and API environment. Never log tokens or the client secret.

On a `401`, a refresh-enabled client attempts one refresh and retries the
request once. If FreeAgent omits a new refresh token, the client keeps the old
one. With no store, updated tokens live only in memory. If `Save` fails, the
client retains the updated credentials and returns the storage error without
retrying the original request.

## Cancellation and deadlines

Pass a non-nil `context.Context` first to resource operations, `Paginate`,
`DoRequest`, `APIRequest` and `ExchangeAuthorizationCode`. In an HTTP handler,
pass `r.Context()` to stop work when the caller disconnects. A deadline applies
across all pages, retries and attachment downloads, not just the first request.

Canceling a request stops its wait for a shared token refresh. Rotation and
`TokenStore.Save` can finish for other callers, using a separate deadline based
on the HTTP client timeout (30 seconds if unset). A store should honour its
context. Do not retry a canceled write without checking whether it succeeded.

When creating a bill, expense, draft invoice, journal set, timeslip or bank transaction explanation,
the SDK uses the response URL first, then the `Location` header. If only the
header is available, the result contains just the URL. The SDK does not fetch
the resource automatically. If the response is malformed or contains neither
a resource nor a URL, check FreeAgent before retrying to avoid duplicates.


## Client settings

- **API environment:** `Config.BaseURL` defaults to `https://api.freeagent.com/v2`.
  Use `https://api.sandbox.freeagent.com/v2` for the sandbox. Each client has its own prefix.
- **HTTP:** `Config.HTTPClient` accepts a custom `*http.Client`. The default timeout is 30 seconds per request.
- **Concurrency:** share a client across goroutines. Requests using the same credentials share a single refresh attempt and its result. Use `client.Tokens()` to read a consistent snapshot. Don’t copy a client after first use or modify its fields while it’s in use.
- **IDs and URLs:** use `project.ID()` to extract an ID without a request. If a field expects a full URL, use `client.ResourceURL("/projects/17")`.

## Resource packages

| Package | Operations |
| --- | --- |
| [accounting](accounting/) | Balance sheets and trial balances, including opening balances; profit and loss summaries |
| [accountlocks](accountlocks/) | List account locks and permitted dates; set or remove the user lock (Full Access required) |
| [attachments](attachments/) | Retrieve metadata, download files up to 20 MiB and delete attachments |
| [bank](bank/) | List and retrieve accounts; list, retrieve and delete transactions; manage explanations and their attachments |
| [bankfeeds](bankfeeds/) | List bank feeds or retrieve one by feed ID, including connection status and authentication expiry when available |
| [bills](bills/) | List, retrieve, create, update and delete supplier bills, including line items |
| [categories](categories/) | List grouped categories, retrieve by nominal code and delete empty user-created categories |
| [company](company/) | Company details, business categories and tax timeline |
| [contacts](contacts/) | List, retrieve and delete contacts |
| [expenses](expenses/) | List, retrieve, create and delete expenses; retrieve mileage settings |
| [invoices](invoices/) | List and retrieve invoices and recurring templates, download PDFs, create drafts, delete invoices and retrieve the timeline and default additional text |
| [journalsets](journalsets/) | List, retrieve, create, update and delete journal sets and read opening balances |
| [payroll](payroll/) | List UK payroll periods and payments, retrieve payslips and update payment status |
| [projects](projects/) | List projects by status, retrieve details and delete projects |
| [tasks](tasks/) | List tasks with an optional project filter; retrieve and delete tasks by ID |
| [tax](tax/) | Corporation Tax, VAT and Self Assessment returns |
| [timeslips](timeslips/) | List, retrieve, create, update and delete time entries |
| [users](users/) | List, retrieve and delete users; identify the authenticated user |

### Deleting resources

Delete functions send the request without prompting. Confirm the target in your
application first. Pass an internal numeric ID, not a resource URL or invoice
reference. For `categories.Get` and `categories.Delete`, pass the nominal code as a string so leading
zeros are preserved.

Use `bank.DeleteTransactionExplanationAttachment` for one file and
`bank.DeleteAllTransactionExplanationAttachments` for every file on that
explanation. Neither deletes the explanation itself.

### Journal sets

Journal sets require Tax, Accounting and Users access. Use `journalsets.List`
with `journalsets.ListOptions{Tag: "MYAPP"}` to find tagged sets. **Tagged sets
can only be edited via the API**, not in the FreeAgent app.

For `journalsets.Create`, supply a date, description and entries with category
URLs and signed decimal strings such as `"125.00"` and `"-125.00"`. The SDK checks
that the total is exactly zero. For `journalsets.Update`, omit the entry URL to
add a line, include it to edit a line, or pass the URL and `Destroy: true` to
remove a line. FreeAgent checks the resulting balance.

`journalsets.GetOpeningBalances(ctx, client)` returns opening entries and the
read-only bank account and stock item balances.

### UK payroll

Payroll requires a UK company and Tax and Limited Accounting access. Use the
**ending year** of the tax year: `payroll.List(ctx, client, 2026)` returns both
periods and payments for 2025/26. Periods are numbered 0–11, so
`payroll.Get(ctx, client, 2026, 0)` returns the first period and its payslips.

To change a payment's recorded status, pass its `DueOn` date (YYYY-MM-DD) to
`payroll.SetPaymentStatus(ctx, client, 2026, payment.DueOn, payroll.MarkAsPaid)`.
Use `payroll.MarkAsUnpaid` to reverse the status. Both calls change records and
return the updated tax year.

### Recurring invoices

Use `invoices.ListRecurring(ctx, client, invoices.ListRecurringOptions{ContactID: "42"})`
to list a contact's recurring invoice templates. Set `View` to `"draft"`, `"active"`
or `"inactive"` to filter by status. The SDK handles pagination automatically.

Use `invoices.GetRecurring(ctx, client, "7")` with the **template ID**, not the
ID of a generated invoice. The result includes invoice fields such as `Reference`
alongside `Frequency`, `RecurringStatus`, `NextRecursOn` and `RecurringEndDate`.

### Combine resource packages

Self Assessment functions take an explicit user ID. If you already know it,
pass it directly to avoid the `/users/me` lookup. Otherwise, import `users` and
`tax` alongside the root package:

```go
func myReturns(ctx context.Context, client *freeagent.Client) ([]tax.SelfAssessmentReturn, error) {
	id, err := users.CurrentID(ctx, client)
	if err != nil {
		return nil, err
	}
	return tax.ListSelfAssessmentReturns(ctx, client, id)
}
```

### Work with other endpoints

Use `client.APIRequest` to decode JSON, or `client.DoRequest` for response
headers and buffered bytes. Prefer paths relative to the API prefix, such as
`/company`. Authenticated requests and redirects must use the configured API
origin (scheme, host and port). Temporary attachment downloads are separate and
do not carry the SDK’s bearer token.

### Handle HTTP errors

Use `errors.As` to inspect a failed API or OAuth response, even when a resource
function wraps the error. For example, with `errors` and `net/http` imported:

```go
func isNotFound(err error) bool {
	var apiErr *freeagent.APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}
```

The error message omits the URL and response body. Treat `apiErr.URL` and
`apiErr.Body` as sensitive; inspect them only when needed.

### Pagination

`freeagent.Paginate` requests 100 items per page and uses `X-Total-Count` to
fetch subsequent pages. A missing or invalid count returns only the first page.
An empty array ends pagination. A missing, null or malformed collection on any
page returns an error and no partial results.

## Migrating from the combined CLI and SDK

- Import `github.com/ohheyrj/go-freeagent` instead of the old `/freeagent` subpackage.
- Replace `NewClient()` with `NewClient(cfg)` and `ExchangeAndSaveAuthorizationCode` with `ExchangeAuthorizationCode` plus application-managed storage.
- Supply credentials through `freeagent.Config` rather than setting fields on `Client`. Read rotated tokens with `client.Tokens()`. To switch accounts, create a new client.
- Replace the global `BaseURL` with `Config.BaseURL` and `client.ResourceURL`.
- Replace resource methods such as `client.ListProjects(view)` with package functions such as `projects.List(ctx, client, view)`. Pass the caller's context first, including to `client.APIRequest`, `client.DoRequest` and `freeagent.Paginate`.
- Implement `TokenStore.Save(ctx, tokens)` to persist rotated tokens. Save the initial token pair yourself, as shown in [Exchange an authorization code](#exchange-an-authorization-code).
- Pass a positive numeric user ID to `tax.ListSelfAssessmentReturns` and `tax.GetSelfAssessmentReturn`. For the authenticated user, see [Combine resource packages](#combine-resource-packages).
- Use `errors.As` with `*freeagent.APIError` rather than matching HTTP error strings. See [Handle HTTP errors](#handle-http-errors).

### Changes for early adopters of the split packages

| Previous API | Replacement |
| --- | --- |
| `expenses.ExpenseItem` | `expenses.Expense` |
| `categories.CategoryList` | `categories.ListResult` |
| `accounting.GetBalanceSheetOptions` | `accounting.BalanceSheetOptions` |
| `invoice["url"]` after `invoices.Create` | `invoice.URL` on the returned `invoices.Invoice` |

Invoice creation now returns the same model as `invoices.Get`. Use `invoice.Reference`
and `invoice.Status` directly. Fields not represented by the model are not retained.
For bank, expense and timeslip ID parameters, pass positive decimal IDs rather
than URLs. Omit unused optional filters; a non-nil timeslip update ID must be valid.
Resource reads now report missing or null response envelopes as errors rather
than returning zero values.

## Development

```sh
go test -race ./...
go vet ./...
go mod tidy -diff
```

For statement coverage across packages:

```sh
go test -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

## Releasing

The [Release workflow](.github/workflows/release.yml) runs on pushes to `main`.
Release Please opens or updates a release PR based on Conventional Commits
(`feat:` for features, `fix:` for fixes). If you squash-merge, use a conventional
PR title so the resulting commit keeps that prefix.

To release, **merge the release PR**. Release Please creates the version tag and
GitHub release with changelog notes. The tag versions the Go module directly;
there is no separate publishing step or CLI binary build.

GitHub repository setup:

- Under **Settings → Actions → General**, allow GitHub Actions to create pull
  requests if using the default `GITHUB_TOKEN`. If release PRs need to trigger
  CI without approval, set `RELEASE_PLEASE_TOKEN` to a fine-grained token with
  write access to this repository's contents, pull requests, and issues.

## License

[MIT](LICENSE)
