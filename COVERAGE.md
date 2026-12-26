# FreeAgent API coverage

| Measure | Go SDK |
| --- | --- |
| API areas with dedicated support | **27 of 48 (56.3%)** — 14 complete, 13 partial |
| In-scope endpoints supported | **86 of 211 (40.8%)** |

This page tracks the current source tree, not necessarily the latest release.
The [FreeAgent API index](https://dev.freeagent.com/docs) and OAuth documentation
cover 52 pages here. Of these, 49 describe distinct API areas. Currencies and
Depreciation Profiles are reference material. Self Assessment Returns links to
Income Tax Returns, so those endpoints count only once.

## API resource coverage

**Complete** means the SDK supports every in-scope endpoint in that area,
**Partial** means it supports some, and **—** means none. Counts show supported
endpoints over in-scope endpoints. Complete does not imply support for every
field, filter or workflow. See [Supported operations](#supported-operations)
for individual limitations.

| FreeAgent API documentation | Go SDK | Missing operations |
| --- | --- | --- |
| [Account Locks](https://dev.freeagent.com/docs/account_locks) | Complete (3/3) | None |
| [Accountancy Practice API](https://dev.freeagent.com/docs/accountancy_practice_api) | Out of scope | N/A |
| [Attachments](https://dev.freeagent.com/docs/attachments) | Complete (2/2) | None |
| [Balance Sheet](https://dev.freeagent.com/docs/balance_sheet) | Complete (2/2) | None |
| [Bank Accounts](https://dev.freeagent.com/docs/bank_accounts) | Complete (2/2) | None (read-only scope) |
| [Bank Feeds](https://dev.freeagent.com/docs/bank_feeds) | Complete (2/2) | None |
| [Bank Transaction Explanation Attachments](https://dev.freeagent.com/docs/bank_transaction_explanation_attachments) | Complete (4/4) | None |
| [Bank Transaction Explanations](https://dev.freeagent.com/docs/bank_transaction_explanations) | Complete (5/5) | None |
| [Bank Transactions](https://dev.freeagent.com/docs/bank_transactions) | Partial (3/4) | Upload a bank statement |
| [Bills](https://dev.freeagent.com/docs/bills) | Complete (5/5) | None |
| [Capital Asset Types](https://dev.freeagent.com/docs/capital_asset_types) | — (0/5) | all |
| [Capital Assets](https://dev.freeagent.com/docs/capital_assets) | — (0/2) | all |
| [Cashflow](https://dev.freeagent.com/docs/cashflow) | — (0/1) | all |
| [Categories](https://dev.freeagent.com/docs/categories) | Partial (3/5) | Create, update |
| [CIS Bands](https://dev.freeagent.com/docs/cis_bands) | — (0/1) | all |
| [CIS Settings](https://dev.freeagent.com/docs/cis_settings) | — (0/2) | all |
| [Company](https://dev.freeagent.com/docs/company) | Complete (3/3) | None |
| [Contacts](https://dev.freeagent.com/docs/contacts) | Partial (3/5) | Create, update |
| [Corporation Tax Returns](https://dev.freeagent.com/docs/corporation_tax_returns) | Partial (2/6) | Mark return as filed, unfiled, paid or unpaid |
| [Credit Note Reconciliations](https://dev.freeagent.com/docs/credit_note_reconciliations) | — (0/5) | all |
| [Credit Notes](https://dev.freeagent.com/docs/credit_notes) | — (0/9) | all |
| [Currencies](https://dev.freeagent.com/docs/currencies) | Reference only | N/A |
| [Depreciation Profiles](https://dev.freeagent.com/docs/depreciation_profiles) | Reference only | N/A |
| [Email Addresses](https://dev.freeagent.com/docs/email_addresses) | — (0/1) | all |
| [Estimates](https://dev.freeagent.com/docs/estimates) | — (0/19) | all |
| [Expenses](https://dev.freeagent.com/docs/expenses) | Partial (5/6) | Update |
| [Final Accounts Reports](https://dev.freeagent.com/docs/final_accounts_reports) | — (0/4) | all |
| [Hire Purchases](https://dev.freeagent.com/docs/hire_purchases) | — (0/2) | all |
| [Income Tax Returns](https://dev.freeagent.com/docs/income_tax_returns) | Partial (2/6) | Mark return as filed or unfiled; mark payment as paid or unpaid |
| [Invoices](https://dev.freeagent.com/docs/invoices) | Partial (7/18) | Update, duplicate, email, collect by Direct Debit; mark as sent, scheduled, draft or cancelled; convert to credit note; set or delete default additional text |
| [Journal Sets](https://dev.freeagent.com/docs/journal_sets) | Complete (6/6) | None |
| [MTD Income Tax Returns](https://dev.freeagent.com/docs/mtd_income_tax_returns) | — (0/7) | all |
| [Notes](https://dev.freeagent.com/docs/notes) | — (0/5) | all |
| [OAuth](https://dev.freeagent.com/docs/oauth) | Partial (1/2) | Open browser authorisation page (handled by the application) |
| [Payroll](https://dev.freeagent.com/docs/payroll) | Complete (4/4) | None |
| [Payroll Profiles](https://dev.freeagent.com/docs/payroll_profiles) | — (0/1) | all |
| [Price List Items](https://dev.freeagent.com/docs/price_list_items) | — (0/5) | all |
| [Profit & Loss](https://dev.freeagent.com/docs/profit_and_loss) | Complete (1/1) | None |
| [Projects](https://dev.freeagent.com/docs/projects) | Partial (3/5) | Create, update |
| [Properties](https://dev.freeagent.com/docs/properties) | — (0/5) | all |
| [Recurring Invoices](https://dev.freeagent.com/docs/recurring_invoices) | Complete (2/2) | None |
| [Sales Tax](https://dev.freeagent.com/docs/sales_tax) | — (0/1) | all |
| [Sales Tax Periods](https://dev.freeagent.com/docs/sales_tax_periods) | — (0/5) | all |
| [Self Assessment Returns](https://dev.freeagent.com/docs/self_assessment_returns) | Alias of Income Tax Returns | N/A |
| [Stock Items](https://dev.freeagent.com/docs/stock_items) | — (0/2) | all |
| [Tasks](https://dev.freeagent.com/docs/tasks) | Partial (3/5) | Create, update |
| [Timeslips](https://dev.freeagent.com/docs/timeslips) | Partial (5/7) | Start timer, stop timer |
| [Tracking Groups](https://dev.freeagent.com/docs/tracking_groups) | — (0/2) | all |
| [Transactions](https://dev.freeagent.com/docs/transactions) | — (0/2) | all |
| [Trial Balance](https://dev.freeagent.com/docs/trial_balance) | Complete (2/2) | None |
| [Users](https://dev.freeagent.com/docs/users) | Partial (4/7) | Create, update, update personal profile |
| [VAT Returns](https://dev.freeagent.com/docs/vat_returns) | Partial (2/6) | Mark return as filed or unfiled; mark payment as paid or unpaid |

### How endpoints are counted

- Coverage excludes the Accountancy Practice API (5 endpoints) and bank account
  creation, updates and deletion (3 endpoints). This leaves 48 of 49 areas and
  211 of 219 documented endpoints in scope.
- Count each HTTP method and path once per area. Query filters, payload variants
  and multiple SDK helpers for the same endpoint do not add endpoints.
- Count only dedicated SDK support. Generic `Client.APIRequest`, `Client.DoRequest`
  and `Paginate` are excluded. These figures do not measure Go test coverage.
- OAuth code exchange and refresh share `POST /token_endpoint`. The application
  opens `GET /approve_app`, so only one of the two OAuth endpoints is covered.
- The Tasks documentation shows `DELETE /users/:id` under “Delete a task”.
  The SDK uses `DELETE /tasks/:id` instead. This inferred path and the documented
  singular `DELETE /bank_transaction/:id` have not been verified in a sandbox.

## Supported operations

Paths are relative to `/v2`. Resource operations take a `context.Context` followed by a `*freeagent.Client`.

| Endpoint | Go SDK | Scope |
| --- | --- | --- |
| `GET /account_locks` | `accountlocks.List` | Lists all locks and the permitted date range for the user lock. |
| `PUT /account_locks` | `accountlocks.Set` | Creates or updates the user lock through a `YYYY-MM-DD` date. |
| `DELETE /account_locks` | `accountlocks.Delete` | Removes only the user lock. |
| `GET /accounting/balance_sheet` | `accounting.GetBalanceSheet` | Fetches a balance sheet with an optional `as_at_date` filter. |
| `GET /accounting/balance_sheet/opening_balances` | `accounting.GetBalanceSheetOpeningBalances` | Fetches the opening balance sheet. |
| `GET /accounting/profit_and_loss/summary` | `accounting.GetProfitAndLossSummary` | Fetches the summary for the current accounting year to date; no filters. |
| `GET /accounting/trial_balance/summary` | `accounting.GetTrialBalanceSummary` | Fetches account totals with optional `to_date` and `from_date` filters. |
| `GET /accounting/trial_balance/summary/opening_balances` | `accounting.GetTrialBalanceOpeningBalances` | Paginates opening trial balance entries. |
| `GET /attachments/:id` | `attachments.Get`, `attachments.GetContent` | `attachments.Get` fetches metadata and temporary URLs by internal attachment ID. `attachments.GetContent` also downloads the original file from `content_src` and returns raw bytes (20 MiB SDK limit). |
| `DELETE /attachments/:id` | `attachments.Delete` | Deletes a single attachment. |
| `GET /bank_accounts` | `bank.ListAccounts` | Lists bank accounts by view. |
| `GET /bank_accounts/:id` | `bank.Get` | Fetches one bank account by internal numeric ID. |
| `GET /bank_feeds` | `bankfeeds.List` | Lists bank feeds with automatic pagination. |
| `GET /bank_feeds/:id` | `bankfeeds.Get` | Fetches a feed by its internal ID, not the bank account ID. |
| `GET /bank_transactions` | `bank.ListTransactions` | Lists transactions for a bank account, with view and date filters. |
| `GET /bank_transactions/:id` | `bank.GetTransaction` | Fetches one transaction by internal ID, including its date, amount, unexplained amount, and any nested explanations with their review status. |
| `DELETE /bank_transaction/:id` | `bank.DeleteTransaction` | Deletes a fully unexplained transaction. |
| `GET /bank_transaction_explanations` | `bank.ListTransactionExplanations`, `bank.FetchAttachmentMap` | Lists explanations by bank account and exposes explanation, transaction, category, and attachment URLs in JSON. Does not download attachments. |
| `GET /bank_transaction_explanations/:id` | `bank.GetTransactionExplanation` | Fetches one explanation by its internal explanation ID, including attachment URLs. |
| `POST /bank_transaction_explanations` | `bank.CreateTransactionExplanation` | Categorizes an existing transaction. |
| `PUT /bank_transaction_explanations/:id` | `bank.ApproveTransactionExplanation`, `bank.UpdateTransactionExplanation` | Clears `marked_for_review` to approve a suggestion, or updates the category or description. |
| `DELETE /bank_transaction_explanations/:id` | `bank.DeleteTransactionExplanation` | Removes an explanation by internal ID without deleting the underlying transaction. |
| `GET /bank_transaction_explanations/:id/attachments` | `bank.ListTransactionExplanationAttachments` | Lists attachment metadata for one explanation by its internal ID. Does not download files. |
| `POST /bank_transaction_explanations/:id/attachments` | `bank.CreateTransactionExplanationAttachment` | Uploads one file and returns the full attachment list. |
| `PUT /bank_transaction_explanations/:id/attachments` | `bank.DeleteTransactionExplanationAttachment` | Removes one attachment without removing the others. |
| `DELETE /bank_transaction_explanations/:id/attachments` | `bank.DeleteAllTransactionExplanationAttachments` | Removes all files from one explanation. |
| `GET /bills` | `bills.List` | Paginates bills by view, dates, update timestamp, contact or project. Set `NestedBillItems` to include line items. |
| `GET /bills/:id` | `bills.Get` | Fetches a bill by internal numeric ID. |
| `POST /bills` | `bills.Create` | Creates a bill with 1–40 items and an optional attachment. |
| `PUT /bills/:id` | `bills.Update` | Updates selected fields and adds, edits or deletes individual line items. |
| `DELETE /bills/:id` | `bills.Delete` | Deletes a bill by internal numeric ID. |
| `GET /categories` | `categories.List` | Returns categories grouped by type; supports `sub_accounts=true`. |
| `GET /categories/:nominal_code` | `categories.Get` | Fetches a category by nominal code, including any subaccount suffix. |
| `DELETE /categories/:nominal_code` | `categories.Delete` | Deletes an empty, user-created category by nominal code. |
| `GET /company` | `company.GetInfo` | Fetches basic company information and annual accounting periods. |
| `GET /company/business_categories` | `company.ListBusinessCategories` | Lists the names available for a company's business category. |
| `GET /company/tax_timeline` | `company.GetTaxTimeline` | Fetches upcoming deadlines and payments, with amounts when present. |
| `GET /contacts` | `contacts.List` | Paginates contacts by view. Defaults to active contacts; `all` includes hidden contacts. |
| `GET /contacts/:id` | `contacts.Get` | Looks up a contact's resource URL and name fields by internal numeric ID. |
| `DELETE /contacts/:id` | `contacts.Delete` | Deletes a contact. |
| `GET /corporation_tax_returns` | `tax.ListCorpTaxReturns` | Lists Corporation Tax returns with filing and payment details. |
| `GET /corporation_tax_returns/:period_ends_on` | `tax.GetCorpTaxReturn` | Fetches one return by its `YYYY-MM-DD` period-end date. |
| `GET /expenses` | `expenses.List` | Paginates automatically and filters by view, date range, update timestamp, and project. |
| `GET /expenses/:id` | `expenses.Get` | Fetches one expense by internal numeric ID, including attachment metadata when available. |
| `GET /expenses/mileage_settings` | `expenses.GetMileageSettings` | Returns historical engine options and mileage rates. |
| `POST /expenses` | `expenses.Create` | Creates an expense with an optional new attachment (up to 5 MB) or existing file URL. |
| `DELETE /expenses/:id` | `expenses.Delete` | Deletes an expense. |
| `GET /invoices` | `invoices.List` | Paginates automatically and supports view filters. Does not expose other list parameters. |
| `GET /invoices/:id` | `invoices.Get` | Fetches invoice details and line items by internal invoice ID, not reference. |
| `GET /invoices/:id/pdf` | `invoices.GetPDF` | Fetches an invoice by internal ID and decodes `pdf.content` into raw PDF bytes. |
| `GET /invoices/timeline` | `invoices.GetTimeline` | Returns the company-wide invoice timeline. |
| `GET /invoices/default_additional_text` | `invoices.GetDefaultAdditionalText` | Returns the default text for new invoices. |
| `POST /invoices` | `invoices.Create` | Creates a draft with custom line items, tax, discounts and payment preferences, or project billing. |
| `DELETE /invoices/:id` | `invoices.Delete` | Deletes an invoice by ID, not reference. |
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
| `DELETE /projects/:id` | `projects.Delete` | Deletes a project. |
| `GET /recurring_invoices` | `invoices.ListRecurring` | Paginates recurring invoice templates with optional view and contact filters. |
| `GET /recurring_invoices/:id` | `invoices.GetRecurring` | Fetches invoice details and the schedule by internal template ID. |
| `GET /tasks` | `tasks.List` | Lists tasks with an optional project filter. |
| `GET /tasks/:id` | `tasks.Get` | Fetches one task by internal numeric ID. |
| `DELETE /tasks/:id` | `tasks.Delete` | Deletes a task by internal ID. |
| `GET /timeslips` | `timeslips.List` | Supports view, user, project, task, and date filters. |
| `GET /timeslips/:id` | `timeslips.Get` | Fetches one time entry by internal numeric ID. |
| `POST /timeslips` | `timeslips.Create` | Creates a time entry. |
| `PUT /timeslips/:id` | `timeslips.Update` | Updates only the specified fields. |
| `DELETE /timeslips/:id` | `timeslips.Delete` | Deletes a time entry. |
| `GET /users` | `users.List` | Lists users in the default view. |
| `GET /users/:id` | `users.Get` | Fetches one user by internal numeric ID. |
| `GET /users/me` | `users.GetCurrent` | Fetches the authenticated user's profile. |
| `DELETE /users/:id` | `users.Delete` | Deletes a user by internal ID. |
| `GET /users/:user_id/self_assessment_returns` | `tax.ListSelfAssessmentReturns` | Lists the specified user's Self Assessment returns, including payments. |
| `GET /users/:user_id/self_assessment_returns/:period_ends_on` | `tax.GetSelfAssessmentReturn` | Fetches one return for the specified user by period-end date. |
| `GET /vat_returns` | `tax.ListVATReturns` | Lists VAT return summaries, including filing and payment or refund details. |
| `GET /vat_returns/:period_ends_on` | `tax.GetVATReturn` | Fetches a single VAT return by period-end date, including its breakdown when available. |
| `GET /approve_app` | — | Opens the browser authorization page. |
| `POST /token_endpoint` (authorization code) | `freeagent.ExchangeAuthorizationCode` | Returns tokens to the caller without saving them. |
| `POST /token_endpoint` (refresh token) | Automatic in `Client.DoRequest` | With refresh credentials, refreshes once on `401` and optionally saves tokens via `TokenStore`. |
