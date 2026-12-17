# FreeAgent API coverage

**Go SDK: 38.5% (20 of 52 API areas) · CLI: 26.9% (14 of 52 API areas)**

Each percentage counts API areas with at least one supported operation,
including OAuth. It measures API areas covered, not individual endpoints.

This page tracks the current source tree, not necessarily the latest release.
The first table lists every API resource area in the
[official FreeAgent API index](https://dev.freeagent.com/docs), plus OAuth.
**Partial** means at least one operation is supported, not the entire API.
A dash means no dedicated support. Generic SDK helpers such as
`Client.APIRequest`, `Client.DoRequest`, and `Paginate` do not count as coverage.

## API resource coverage

| FreeAgent API documentation | Go SDK | CLI |
| --- | --- | --- |
| [Account Locks](https://dev.freeagent.com/docs/account_locks) | — | — |
| [Accountancy Practice API](https://dev.freeagent.com/docs/accountancy_practice_api) | — | — |
| [Attachments](https://dev.freeagent.com/docs/attachments) | Partial | — |
| [Balance Sheet](https://dev.freeagent.com/docs/balance_sheet) | Partial | — |
| [Bank Accounts](https://dev.freeagent.com/docs/bank_accounts) | Partial | Partial |
| [Bank Feeds](https://dev.freeagent.com/docs/bank_feeds) | — | — |
| [Bank Transaction Explanation Attachments](https://dev.freeagent.com/docs/bank_transaction_explanation_attachments) | Partial | Partial |
| [Bank Transaction Explanations](https://dev.freeagent.com/docs/bank_transaction_explanations) | Partial | Partial |
| [Bank Transactions](https://dev.freeagent.com/docs/bank_transactions) | Partial | Partial |
| [Bills](https://dev.freeagent.com/docs/bills) | — | — |
| [Capital Asset Types](https://dev.freeagent.com/docs/capital_asset_types) | — | — |
| [Capital Assets](https://dev.freeagent.com/docs/capital_assets) | — | — |
| [Cashflow](https://dev.freeagent.com/docs/cashflow) | — | — |
| [Categories](https://dev.freeagent.com/docs/categories) | Partial | Partial |
| [CIS Bands](https://dev.freeagent.com/docs/cis_bands) | — | — |
| [CIS Settings](https://dev.freeagent.com/docs/cis_settings) | — | — |
| [Company](https://dev.freeagent.com/docs/company) | Partial | — |
| [Contacts](https://dev.freeagent.com/docs/contacts) | Partial | — |
| [Corporation Tax Returns](https://dev.freeagent.com/docs/corporation_tax_returns) | Partial | Partial |
| [Credit Note Reconciliations](https://dev.freeagent.com/docs/credit_note_reconciliations) | — | — |
| [Credit Notes](https://dev.freeagent.com/docs/credit_notes) | — | — |
| [Currencies](https://dev.freeagent.com/docs/currencies) | — | — |
| [Depreciation Profiles](https://dev.freeagent.com/docs/depreciation_profiles) | — | — |
| [Email Addresses](https://dev.freeagent.com/docs/email_addresses) | — | — |
| [Estimates](https://dev.freeagent.com/docs/estimates) | — | — |
| [Expenses](https://dev.freeagent.com/docs/expenses) | Partial | — |
| [Final Accounts Reports](https://dev.freeagent.com/docs/final_accounts_reports) | — | — |
| [Hire Purchases](https://dev.freeagent.com/docs/hire_purchases) | — | — |
| [Income Tax Returns](https://dev.freeagent.com/docs/income_tax_returns) | Partial | Partial |
| [Invoices](https://dev.freeagent.com/docs/invoices) | Partial | Partial |
| [Journal Sets](https://dev.freeagent.com/docs/journal_sets) | — | — |
| [MTD Income Tax Returns](https://dev.freeagent.com/docs/mtd_income_tax_returns) | — | — |
| [Notes](https://dev.freeagent.com/docs/notes) | — | — |
| [OAuth](https://dev.freeagent.com/docs/oauth) | Code exchange and automatic refresh | `auth login` and automatic refresh |
| [Payroll](https://dev.freeagent.com/docs/payroll) | — | — |
| [Payroll Profiles](https://dev.freeagent.com/docs/payroll_profiles) | — | — |
| [Price List Items](https://dev.freeagent.com/docs/price_list_items) | — | — |
| [Profit & Loss](https://dev.freeagent.com/docs/profit_and_loss) | Partial | — |
| [Projects](https://dev.freeagent.com/docs/projects) | Partial | Partial |
| [Properties](https://dev.freeagent.com/docs/properties) | — | — |
| [Recurring Invoices](https://dev.freeagent.com/docs/recurring_invoices) | — | — |
| [Sales Tax](https://dev.freeagent.com/docs/sales_tax) | — | — |
| [Sales Tax Periods](https://dev.freeagent.com/docs/sales_tax_periods) | — | — |
| [Self Assessment Returns](https://dev.freeagent.com/docs/self_assessment_returns) | — | — |
| [Stock Items](https://dev.freeagent.com/docs/stock_items) | — | — |
| [Tasks](https://dev.freeagent.com/docs/tasks) | Partial | Partial |
| [Timeslips](https://dev.freeagent.com/docs/timeslips) | Partial | Partial |
| [Tracking Groups](https://dev.freeagent.com/docs/tracking_groups) | — | — |
| [Transactions](https://dev.freeagent.com/docs/transactions) | — | — |
| [Trial Balance](https://dev.freeagent.com/docs/trial_balance) | Partial | — |
| [Users](https://dev.freeagent.com/docs/users) | Partial | Partial |
| [VAT Returns](https://dev.freeagent.com/docs/vat_returns) | Partial | Partial |

The [Self Assessment Returns](https://dev.freeagent.com/docs/self_assessment_returns)
page points to Income Tax Returns; its operations are counted only under Income
Tax Returns above.

## Supported operations

Paths are relative to `/v2`. Parentheses indicate a request made internally
by a CLI command, rather than a standalone command for that endpoint.

| Endpoint | Go SDK | CLI | Scope |
| --- | --- | --- | --- |
| `GET /accounting/balance_sheet` | `Client.GetBalanceSheet` | — | Fetches a balance sheet with an optional `as_at_date` filter. |
| `GET /accounting/profit_and_loss/summary` | `Client.GetProfitAndLossSummary` | — | Fetches the summary for the current accounting year to date; no filters. |
| `GET /accounting/trial_balance/summary` | `Client.GetTrialBalanceSummary` | — | Fetches account totals with optional `to_date` and `from_date` filters. |
| `GET /attachments/:id` | `Client.GetAttachment`, `Client.GetAttachmentContent` | — | `GetAttachment` fetches metadata and temporary URLs by internal attachment ID. `GetAttachmentContent` also downloads the original file from `content_src` and returns raw bytes (20 MiB SDK limit). |
| `GET /bank_accounts` | `Client.ListBankAccounts` | `bank-accounts list` | Lists bank accounts by view. |
| `GET /bank_transactions` | `Client.ListBankTransactions` | `bank-accounts transactions` | Lists transactions for a bank account, with view and date filters. |
| `GET /bank_transactions/:id` | `Client.GetBankTransaction` | (`bank-accounts explain`) | Fetches one transaction by internal ID, including its date, amount, unexplained amount, and any nested explanations with their review status. |
| `GET /bank_transaction_explanations` | `Client.ListBankTransactionExplanations`, `Client.FetchAttachmentMap` | `bank-accounts explanations`, (`bank-accounts transactions`) | Lists explanations by bank account and exposes explanation, transaction, category, and attachment URLs in JSON. Does not download attachments. |
| `GET /bank_transaction_explanations/:id` | `Client.GetBankTransactionExplanation` | — | Fetches one explanation by its internal explanation ID, including attachment URLs. |
| `POST /bank_transaction_explanations` | `Client.CreateBankTransactionExplanation` | `bank-accounts explain` | Categorizes an existing transaction. The CLI supports fully unexplained outgoing payments and can preview the payload with `--dry-run`. |
| `PUT /bank_transaction_explanations/:id` | `Client.ApproveBankTransactionExplanation`, `Client.UpdateBankTransactionExplanation` | — | Clears `marked_for_review` to approve a suggestion, or updates the category or description. |
| `DELETE /bank_transaction_explanations/:id` | `Client.DeleteBankTransactionExplanation` | — | Removes an explanation by internal ID without deleting the underlying transaction. |
| `GET /bank_transaction_explanations/:id/attachments` | `Client.ListBankTransactionExplanationAttachments` | `bank-accounts explanation-attachments` | Lists attachment metadata for one explanation by its internal ID. Does not download files. |
| `POST /bank_transaction_explanations/:id/attachments` | `Client.CreateBankTransactionExplanationAttachment` | — | Uploads one file and returns the full attachment list. |
| `PUT /bank_transaction_explanations/:id/attachments` | `Client.DeleteBankTransactionExplanationAttachment` | — | Removes one attachment. Does not expose other updates or remove all attachments. |
| `GET /categories` | `Client.ListCategories` | `categories list` | Returns categories grouped by type; supports `sub_accounts=true`. The CLI can filter by group locally. |
| `GET /company` | `Client.GetCompanyInfo` | — | Fetches basic company information and annual accounting periods. |
| `GET /company/business_categories` | `Client.ListBusinessCategories` | — | Lists the names available for a company's business category. |
| `GET /company/tax_timeline` | `Client.GetTaxTimeline` | — | Fetches upcoming deadlines and payments, with amounts when present. |
| `GET /contacts` | `Client.ListContacts` | — | Paginates contacts by view. Defaults to active contacts; `all` includes hidden contacts. |
| `GET /contacts/:id` | `Client.GetContact` | — | Looks up a contact's resource URL and name fields by internal numeric ID. |
| `GET /corporation_tax_returns` | `Client.ListCorpTaxReturns` | `corporation-tax-returns list` | Lists Corporation Tax returns with filing and payment details. |
| `GET /corporation_tax_returns/:period_ends_on` | `Client.GetCorpTaxReturn` | `corporation-tax-returns get` | Fetches one return by its `YYYY-MM-DD` period-end date. |
| `GET /expenses` | `Client.ListExpenses` | — | Paginates automatically and filters by view, date range, update timestamp, and project. |
| `GET /expenses/:id` | `Client.GetExpense` | — | Fetches one expense by internal numeric ID, including attachment metadata when available. |
| `POST /expenses` | `Client.CreateExpense` | — | Creates an expense with an optional new attachment (up to 5 MB) or existing file URL. |
| `GET /invoices` | `Client.ListInvoices` | `invoices list` | Paginates automatically and supports view filters. Does not expose other list parameters. |
| `GET /invoices/:id` | `Client.GetInvoice` | — | Fetches invoice details and line items by internal invoice ID, not reference. |
| `GET /invoices/:id/pdf` | `Client.GetInvoicePDF` | — | Fetches an invoice by internal ID and decodes `pdf.content` into raw PDF bytes. |
| `POST /invoices` | `Client.CreateInvoice` | `invoices create` | Creates a draft with custom line items, tax, discounts and payment preferences, or project billing. The CLI bills a project's unbilled timeslips. |
| `GET /projects` | `Client.ListProjects` | `projects list` | Lists projects by view. |
| `GET /projects/:id` | `Client.GetProject` | (`invoices create`) | Fetches a project by internal ID, including its contact URL and currency. |
| `GET /tasks` | `Client.ListTasks` | `tasks list` | Lists tasks with an optional project filter. |
| `GET /timeslips` | `Client.ListTimeslips` | `timeslips list` | Supports view, user, project, task, and date filters. |
| `POST /timeslips` | `Client.CreateTimeslip` | `timeslips add` | Creates a time entry. |
| `PUT /timeslips/:id` | `Client.UpdateTimeslip` | `timeslips update` | Updates only the specified fields. |
| `DELETE /timeslips/:id` | `Client.DeleteTimeslip` | `timeslips delete` | Deletes a time entry. |
| `GET /users` | `Client.ListUsers` | `users list` | Lists users in the default view. |
| `GET /users/me` | `Client.GetCurrentUser` | (`self-assessment-returns list`, `self-assessment-returns get`) | Fetches the authenticated user's name and resource URL. |
| `GET /users/:user_id/self_assessment_returns` | `Client.ListCurrentUserSelfAssessmentReturns` | `self-assessment-returns list` | Lists the authenticated user's Self Assessment returns, including payments. |
| `GET /users/:user_id/self_assessment_returns/:period_ends_on` | `Client.GetCurrentUserSelfAssessmentReturn` | `self-assessment-returns get` | Fetches one return for the authenticated user by its period-end date. |
| `GET /vat_returns` | `Client.ListVATReturns` | `vat-returns list` | Lists VAT return summaries, including filing and payment or refund details. |
| `GET /vat_returns/:period_ends_on` | `Client.GetVATReturn` | `vat-returns get` | Fetches a single VAT return by period-end date, including its breakdown when available. |
| `GET /approve_app` | — | (`auth login`) | Opens the browser authorization page. |
| `POST /token_endpoint` (authorization code) | `ExchangeAndSaveAuthorizationCode` | (`auth login`) | Exchanges an authorization code and caches the tokens. |
| `POST /token_endpoint` (refresh token) | Automatic in `Client.DoRequest` | Automatic | Refreshes the access token after a `401` response. |
