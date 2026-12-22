# FreeAgent API coverage

**Go SDK: 48.1% (25 of 52 API areas)**

The percentage counts API areas with at least one supported operation,
including OAuth. It measures API areas covered, not individual endpoints.

This page tracks the current source tree, not necessarily the latest release.
The first table lists every API resource area in the
[official FreeAgent API index](https://dev.freeagent.com/docs), plus OAuth.
**Partial** means at least one operation is supported, not the entire API.
A dash means no dedicated support. Generic SDK helpers such as
`Client.APIRequest`, `Client.DoRequest`, and `Paginate` do not count as coverage.

## API resource coverage

| FreeAgent API documentation | Go SDK | FreeAgent API documentation | Go SDK |
| --- | --- | --- | --- |
| [Account Locks](https://dev.freeagent.com/docs/account_locks) | — | [Accountancy Practice API](https://dev.freeagent.com/docs/accountancy_practice_api) | — |
| [Attachments](https://dev.freeagent.com/docs/attachments) | Partial | [Balance Sheet](https://dev.freeagent.com/docs/balance_sheet) | Partial |
| [Bank Accounts](https://dev.freeagent.com/docs/bank_accounts) | Partial | [Bank Feeds](https://dev.freeagent.com/docs/bank_feeds) | — |
| [Bank Transaction Explanation Attachments](https://dev.freeagent.com/docs/bank_transaction_explanation_attachments) | Partial | [Bank Transaction Explanations](https://dev.freeagent.com/docs/bank_transaction_explanations) | Partial |
| [Bank Transactions](https://dev.freeagent.com/docs/bank_transactions) | Partial | [Bills](https://dev.freeagent.com/docs/bills) | Partial |
| [Capital Asset Types](https://dev.freeagent.com/docs/capital_asset_types) | — | [Capital Assets](https://dev.freeagent.com/docs/capital_assets) | — |
| [Cashflow](https://dev.freeagent.com/docs/cashflow) | — | [Categories](https://dev.freeagent.com/docs/categories) | Partial |
| [CIS Bands](https://dev.freeagent.com/docs/cis_bands) | — | [CIS Settings](https://dev.freeagent.com/docs/cis_settings) | — |
| [Company](https://dev.freeagent.com/docs/company) | Partial | [Contacts](https://dev.freeagent.com/docs/contacts) | Partial |
| [Corporation Tax Returns](https://dev.freeagent.com/docs/corporation_tax_returns) | Partial | [Credit Note Reconciliations](https://dev.freeagent.com/docs/credit_note_reconciliations) | — |
| [Credit Notes](https://dev.freeagent.com/docs/credit_notes) | — | [Currencies](https://dev.freeagent.com/docs/currencies) | — |
| [Depreciation Profiles](https://dev.freeagent.com/docs/depreciation_profiles) | — | [Email Addresses](https://dev.freeagent.com/docs/email_addresses) | — |
| [Estimates](https://dev.freeagent.com/docs/estimates) | — | [Expenses](https://dev.freeagent.com/docs/expenses) | Partial |
| [Final Accounts Reports](https://dev.freeagent.com/docs/final_accounts_reports) | — | [Hire Purchases](https://dev.freeagent.com/docs/hire_purchases) | — |
| [Income Tax Returns](https://dev.freeagent.com/docs/income_tax_returns) | Partial | [Invoices](https://dev.freeagent.com/docs/invoices) | Partial |
| [Journal Sets](https://dev.freeagent.com/docs/journal_sets) | Partial | [MTD Income Tax Returns](https://dev.freeagent.com/docs/mtd_income_tax_returns) | — |
| [Notes](https://dev.freeagent.com/docs/notes) | — | [OAuth](https://dev.freeagent.com/docs/oauth) | Code exchange and automatic refresh |
| [Payroll](https://dev.freeagent.com/docs/payroll) | Partial | [Payroll Profiles](https://dev.freeagent.com/docs/payroll_profiles) | — |
| [Price List Items](https://dev.freeagent.com/docs/price_list_items) | — | [Profit & Loss](https://dev.freeagent.com/docs/profit_and_loss) | Partial |
| [Projects](https://dev.freeagent.com/docs/projects) | Partial | [Properties](https://dev.freeagent.com/docs/properties) | — |
| [Recurring Invoices](https://dev.freeagent.com/docs/recurring_invoices) | Partial | [Sales Tax](https://dev.freeagent.com/docs/sales_tax) | — |
| [Sales Tax Periods](https://dev.freeagent.com/docs/sales_tax_periods) | — | [Self Assessment Returns](https://dev.freeagent.com/docs/self_assessment_returns) | — |
| [Stock Items](https://dev.freeagent.com/docs/stock_items) | — | [Tasks](https://dev.freeagent.com/docs/tasks) | Partial |
| [Timeslips](https://dev.freeagent.com/docs/timeslips) | Partial | [Tracking Groups](https://dev.freeagent.com/docs/tracking_groups) | — |
| [Transactions](https://dev.freeagent.com/docs/transactions) | — | [Trial Balance](https://dev.freeagent.com/docs/trial_balance) | Partial |
| [Users](https://dev.freeagent.com/docs/users) | Partial | [VAT Returns](https://dev.freeagent.com/docs/vat_returns) | Partial |

The [Self Assessment Returns](https://dev.freeagent.com/docs/self_assessment_returns)
page points to Income Tax Returns; its operations are counted only under Income
Tax Returns above.

## Supported operations

Paths are relative to `/v2`. Resource operations take a `context.Context` followed by a `*freeagent.Client`.

| Endpoint | Go SDK | Scope |
| --- | --- | --- |
| `GET /accounting/balance_sheet` | `accounting.GetBalanceSheet` | Fetches a balance sheet with an optional `as_at_date` filter. |
| `GET /accounting/profit_and_loss/summary` | `accounting.GetProfitAndLossSummary` | Fetches the summary for the current accounting year to date; no filters. |
| `GET /accounting/trial_balance/summary` | `accounting.GetTrialBalanceSummary` | Fetches account totals with optional `to_date` and `from_date` filters. |
| `GET /attachments/:id` | `attachments.Get`, `attachments.GetContent` | `attachments.Get` fetches metadata and temporary URLs by internal attachment ID. `attachments.GetContent` also downloads the original file from `content_src` and returns raw bytes (20 MiB SDK limit). |
| `GET /bank_accounts` | `bank.ListAccounts` | Lists bank accounts by view. |
| `GET /bank_transactions` | `bank.ListTransactions` | Lists transactions for a bank account, with view and date filters. |
| `GET /bank_transactions/:id` | `bank.GetTransaction` | Fetches one transaction by internal ID, including its date, amount, unexplained amount, and any nested explanations with their review status. |
| `GET /bank_transaction_explanations` | `bank.ListTransactionExplanations`, `bank.FetchAttachmentMap` | Lists explanations by bank account and exposes explanation, transaction, category, and attachment URLs in JSON. Does not download attachments. |
| `GET /bank_transaction_explanations/:id` | `bank.GetTransactionExplanation` | Fetches one explanation by its internal explanation ID, including attachment URLs. |
| `POST /bank_transaction_explanations` | `bank.CreateTransactionExplanation` | Categorizes an existing transaction. |
| `PUT /bank_transaction_explanations/:id` | `bank.ApproveTransactionExplanation`, `bank.UpdateTransactionExplanation` | Clears `marked_for_review` to approve a suggestion, or updates the category or description. |
| `DELETE /bank_transaction_explanations/:id` | `bank.DeleteTransactionExplanation` | Removes an explanation by internal ID without deleting the underlying transaction. |
| `GET /bank_transaction_explanations/:id/attachments` | `bank.ListTransactionExplanationAttachments` | Lists attachment metadata for one explanation by its internal ID. Does not download files. |
| `POST /bank_transaction_explanations/:id/attachments` | `bank.CreateTransactionExplanationAttachment` | Uploads one file and returns the full attachment list. |
| `PUT /bank_transaction_explanations/:id/attachments` | `bank.DeleteTransactionExplanationAttachment` | Removes one attachment. Does not expose other updates or remove all attachments. |
| `GET /bills` | `bills.List` | Paginates bills by view, dates, update timestamp, contact or project. Set `NestedBillItems` to include line items. |
| `GET /bills/:id` | `bills.Get` | Fetches a bill by internal numeric ID. |
| `POST /bills` | `bills.Create` | Creates a bill with 1–40 items and an optional attachment. |
| `PUT /bills/:id` | `bills.Update` | Updates selected fields and adds, edits or deletes individual line items. |
| `DELETE /bills/:id` | `bills.Delete` | Deletes a bill by internal numeric ID. |
| `GET /categories` | `categories.List` | Returns categories grouped by type; supports `sub_accounts=true`. |
| `GET /company` | `company.GetInfo` | Fetches basic company information and annual accounting periods. |
| `GET /company/business_categories` | `company.ListBusinessCategories` | Lists the names available for a company's business category. |
| `GET /company/tax_timeline` | `company.GetTaxTimeline` | Fetches upcoming deadlines and payments, with amounts when present. |
| `GET /contacts` | `contacts.List` | Paginates contacts by view. Defaults to active contacts; `all` includes hidden contacts. |
| `GET /contacts/:id` | `contacts.Get` | Looks up a contact's resource URL and name fields by internal numeric ID. |
| `GET /corporation_tax_returns` | `tax.ListCorpTaxReturns` | Lists Corporation Tax returns with filing and payment details. |
| `GET /corporation_tax_returns/:period_ends_on` | `tax.GetCorpTaxReturn` | Fetches one return by its `YYYY-MM-DD` period-end date. |
| `GET /expenses` | `expenses.List` | Paginates automatically and filters by view, date range, update timestamp, and project. |
| `GET /expenses/:id` | `expenses.Get` | Fetches one expense by internal numeric ID, including attachment metadata when available. |
| `POST /expenses` | `expenses.Create` | Creates an expense with an optional new attachment (up to 5 MB) or existing file URL. |
| `GET /invoices` | `invoices.List` | Paginates automatically and supports view filters. Does not expose other list parameters. |
| `GET /invoices/:id` | `invoices.Get` | Fetches invoice details and line items by internal invoice ID, not reference. |
| `GET /invoices/:id/pdf` | `invoices.GetPDF` | Fetches an invoice by internal ID and decodes `pdf.content` into raw PDF bytes. |
| `POST /invoices` | `invoices.Create` | Creates a draft with custom line items, tax, discounts and payment preferences, or project billing. |
| `GET /journal_sets` | `journalsets.List` | Paginates sets by date range, update timestamp and tag. |
| `GET /journal_sets/:id` | `journalsets.Get` | Fetches a set and its entries by internal ID. |
| `GET /journal_sets/opening_balances` | `journalsets.GetOpeningBalances` | Returns opening entries plus bank and stock balances. |
| `POST /journal_sets` | `journalsets.Create` | Posts a dated, balanced journal set. |
| `PUT /journal_sets/:id` | `journalsets.Update` | Changes set fields or adds, edits and removes entries. |
| `DELETE /journal_sets/:id` | `journalsets.Delete` | Removes a journal set. |
| `GET /payroll/:year` | `payroll.List` | Returns periods and payments for the UK tax year ending in `year`. |
| `GET /payroll/:year/:period` | `payroll.Get` | Fetches a zero-based period (0–11) including payslips. |
| `PUT /payroll/:year/payments/:payment_date/mark_as_paid` | `payroll.SetPaymentStatus` | Pass `payroll.MarkAsPaid` to mark a payment as paid. |
| `GET /payroll/:year/payments/:payment_date/mark_as_unpaid` | `payroll.SetPaymentStatus` | Pass `payroll.MarkAsUnpaid` to mark a payment as unpaid. This GET changes state. |
| `GET /projects` | `projects.List` | Lists projects by view. |
| `GET /projects/:id` | `projects.Get` | Fetches a project by internal ID, including its contact URL and currency. |
| `GET /recurring_invoices` | `invoices.ListRecurring` | Paginates recurring invoice templates with optional view and contact filters. |
| `GET /recurring_invoices/:id` | `invoices.GetRecurring` | Fetches invoice details and the schedule by internal template ID. |
| `GET /tasks` | `tasks.List` | Lists tasks with an optional project filter. |
| `GET /timeslips` | `timeslips.List` | Supports view, user, project, task, and date filters. |
| `POST /timeslips` | `timeslips.Create` | Creates a time entry. |
| `PUT /timeslips/:id` | `timeslips.Update` | Updates only the specified fields. |
| `DELETE /timeslips/:id` | `timeslips.Delete` | Deletes a time entry. |
| `GET /users` | `users.List` | Lists users in the default view. |
| `GET /users/me` | `users.GetCurrent` | Fetches the authenticated user's name and resource URL. |
| `GET /users/:user_id/self_assessment_returns` | `tax.ListSelfAssessmentReturns` | Lists the specified user's Self Assessment returns, including payments. |
| `GET /users/:user_id/self_assessment_returns/:period_ends_on` | `tax.GetSelfAssessmentReturn` | Fetches one return for the specified user by period-end date. |
| `GET /vat_returns` | `tax.ListVATReturns` | Lists VAT return summaries, including filing and payment or refund details. |
| `GET /vat_returns/:period_ends_on` | `tax.GetVATReturn` | Fetches a single VAT return by period-end date, including its breakdown when available. |
| `GET /approve_app` | — | Opens the browser authorization page. |
| `POST /token_endpoint` (authorization code) | `freeagent.ExchangeAuthorizationCode` | Returns tokens to the caller without saving them. |
| `POST /token_endpoint` (refresh token) | Automatic in `Client.DoRequest` | With refresh credentials, refreshes once on `401` and optionally saves tokens via `TokenStore`. |
