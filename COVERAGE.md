# FreeAgent API coverage

This is the endpoint coverage of the Go SDK and CLI in this repository, compared with the [official FreeAgent API documentation](https://dev.freeagent.com/docs). It describes the current source tree, not necessarily the latest published release.

An SDK entry means a dedicated public method or function. The SDK also exposes `Client.APIRequest`, `Client.DoRequest`, and `Paginate` for making calls yourself; those do not count as dedicated coverage. A CLI entry in parentheses is an internal call made by the named command, not a standalone command. **—** means no dedicated support. A covered endpoint does not imply support for every filter, request field, or response field.

## Resource endpoints

Paths are relative to `/v2`. CLI examples omit the `freeagent` executable prefix.

| Official API resource | Method and path | Go SDK | CLI | Scope |
| --- | --- | --- | --- | --- |
| [Bank Accounts](https://dev.freeagent.com/docs/bank_accounts) | `GET /bank_accounts` | `Client.ListBankAccounts` | `bank-accounts list` | Supports the default view and the standard bank, credit card, and PayPal views. The CLI hides hidden accounts unless `--all` is set. |
| [Bank Transactions](https://dev.freeagent.com/docs/bank_transactions) | `GET /bank_transactions` | `Client.ListBankTransactions` | `bank-accounts transactions` | Requires a bank account ID; supports view and date filters. Does not expose `updated_since` or `last_uploaded`. |
| [Bank Transaction Explanations](https://dev.freeagent.com/docs/bank_transaction_explanations) | `GET /bank_transaction_explanations` | `Client.FetchAttachmentMap` | (`bank-accounts transactions`) | Uses the account-scoped list to report which transaction URLs have attachments. Does not expose the full explanation records or download attachments. |
| [Invoices](https://dev.freeagent.com/docs/invoices) | `POST /invoices` | — | `invoices create` (alias `invoices add`) | Creates a project invoice from unbilled timeslips; not a general-purpose invoice creation command. |
| [Projects](https://dev.freeagent.com/docs/projects) | `GET /projects` | `Client.ListProjects` | `projects list` | Supports the default view and active, completed, cancelled, and hidden views. Also used by `tasks list` and `timeslips list` to resolve project names. |
| [Projects](https://dev.freeagent.com/docs/projects) | `GET /projects/:id` | — | (`invoices create`) | Fetches the project's contact and currency, including on `--dry-run`. No standalone project lookup command. |
| [Tasks](https://dev.freeagent.com/docs/tasks) | `GET /tasks` | `Client.ListTasks` | `tasks list` | Lists tasks with an optional project filter. Also used by `timeslips list` to resolve task names. |
| [Timeslips](https://dev.freeagent.com/docs/timeslips) | `GET /timeslips` | `Client.ListTimeslips` | `timeslips list` | Supports view, user, project, task, and date filters. Does not expose `updated_since` or `nested`. |
| [Timeslips](https://dev.freeagent.com/docs/timeslips) | `POST /timeslips` | `Client.CreateTimeslip` | `timeslips add` | Creates a time entry with user, project, task, date, hours, and an optional comment. The CLI defaults the date to today. |
| [Timeslips](https://dev.freeagent.com/docs/timeslips) | `PUT /timeslips/:id` | `Client.UpdateTimeslip` | `timeslips update <id>` | Sends only the selected fields, including an empty comment when explicitly requested. |
| [Timeslips](https://dev.freeagent.com/docs/timeslips) | `DELETE /timeslips/:id` | `Client.DeleteTimeslip` | `timeslips delete <id>` | The CLI prompts unless `--yes` is supplied. The SDK does not prompt. |
| [Users](https://dev.freeagent.com/docs/users) | `GET /users` | `Client.ListUsers` | `users list` | Uses the API's default view. Also used by `timeslips list` to resolve user names. |

## OAuth

These calls are part of FreeAgent's [OAuth flow](https://dev.freeagent.com/docs/oauth), not resource operations.

| Method and path | Purpose | Go SDK | CLI |
| --- | --- | --- | --- |
| `GET /approve_app` | Open the browser authorization page | — | (`auth login`) |
| `POST /token_endpoint` | Exchange an authorization code | `ExchangeAndSaveAuthorizationCode` | (`auth login`) |
| `POST /token_endpoint` | Refresh an expired access token | Automatic in `Client.DoRequest` after an HTTP 401 | Automatic through the SDK client |

## Not covered

Only the resource calls in the matrix have built-in support. In the resources listed above, notable gaps include single bank account and transaction lookups, bank statement uploads, explanation writes and attachment downloads, invoice listing and lifecycle actions, project and task writes, timeslip lookup by ID and timer operations, and user lookup and management.

Other resources in the [official index](https://dev.freeagent.com/docs) have no dedicated SDK or CLI coverage. These include the Accountancy Practice API, account locks, attachments, bank feeds, bills, capital assets, categories, company, contacts, estimates, expenses, journal sets, payroll, recurring invoices, tax returns, and financial reports. See the official index for the full catalogue.
