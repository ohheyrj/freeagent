# FreeAgent API coverage

This table describes dedicated resource endpoints in the current source tree,
not necessarily the latest release. Paths are relative to `/v2`. See the
[official FreeAgent API docs](https://dev.freeagent.com/docs) for the full API.

A dash means no dedicated support. Parentheses indicate a request made
internally by a CLI command. The SDK's `Client.APIRequest`, `Client.DoRequest`,
and `Paginate` helpers can be used for endpoints without a dedicated method.

| Endpoint | Go SDK | CLI | Scope |
| --- | --- | --- | --- |
| `GET /bank_accounts` | `Client.ListBankAccounts` | `bank-accounts list` | Lists bank accounts by view. |
| `GET /bank_transactions` | `Client.ListBankTransactions` | `bank-accounts transactions` | Lists transactions for a bank account, with view and date filters. |
| `GET /bank_transaction_explanations` | `Client.ListBankTransactionExplanations`, `Client.FetchAttachmentMap` | `bank-accounts explanations`, (`bank-accounts transactions`) | Lists explanations by bank account and exposes explanation, transaction, category, and attachment URLs in JSON. Does not download attachments. |
| `GET /bank_transaction_explanations/:id/attachments` | `Client.ListBankTransactionExplanationAttachments` | `bank-accounts explanation-attachments` | Lists attachment metadata for one explanation by its internal ID. Does not download files. |
| `GET /categories` | `Client.ListCategories` | `categories list` | Returns categories grouped by type; supports `sub_accounts=true`. The CLI can filter by group locally. |
| `GET /invoices` | `Client.ListInvoices` | `invoices list` | Paginates automatically and supports view filters. Does not expose other list parameters. |
| `GET /invoices/:id` | `Client.GetInvoice` | — | Fetches invoice details and line items by internal invoice ID, not reference. |
| `POST /invoices` | — | `invoices create` | Creates a draft invoice from a project's unbilled timeslips. |
| `GET /projects` | `Client.ListProjects` | `projects list` | Lists projects by view. |
| `GET /projects/:id` | — | (`invoices create`) | Fetches the project's contact and currency. |
| `GET /tasks` | `Client.ListTasks` | `tasks list` | Lists tasks with an optional project filter. |
| `GET /timeslips` | `Client.ListTimeslips` | `timeslips list` | Supports view, user, project, task, and date filters. |
| `POST /timeslips` | `Client.CreateTimeslip` | `timeslips add` | Creates a time entry. |
| `PUT /timeslips/:id` | `Client.UpdateTimeslip` | `timeslips update` | Updates only the specified fields. |
| `DELETE /timeslips/:id` | `Client.DeleteTimeslip` | `timeslips delete` | Deletes a time entry. |
| `GET /users` | `Client.ListUsers` | `users list` | Lists users in the default view. |
