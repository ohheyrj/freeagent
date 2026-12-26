# Changelog

## [0.14.0](https://github.com/ohheyrj/go-freeagent/compare/v0.13.0...v0.14.0) (2026-12-26)


### ⚠ BREAKING CHANGES

* remove bank account deletion and define SDK coverage scope ([#56](https://github.com/ohheyrj/go-freeagent/issues/56))

### Features

* add account locks support ([#54](https://github.com/ohheyrj/go-freeagent/issues/54)) ([5a77dd4](https://github.com/ohheyrj/go-freeagent/commit/5a77dd4d315c7e26d6bb971350d6a550e2b740f1))
* add bank feeds support ([#57](https://github.com/ohheyrj/go-freeagent/issues/57)) ([2ac0fa8](https://github.com/ohheyrj/go-freeagent/commit/2ac0fa85f3084cbd98351e94948ec970ad40dddc))


### Code Refactoring

* remove bank account deletion and define SDK coverage scope ([#56](https://github.com/ohheyrj/go-freeagent/issues/56)) ([5680490](https://github.com/ohheyrj/go-freeagent/commit/568049061d11d06d2184de5b2bfc249141d91a0b))

## [0.13.0](https://github.com/ohheyrj/go-freeagent/compare/v0.12.0...v0.13.0) (2026-12-24)


### ⚠ BREAKING CHANGES

* rename Go module to github.com/ohheyrj/go-freeagent ([#50](https://github.com/ohheyrj/go-freeagent/issues/50))

### Features

* add bills package with CRUD operations and nested line items ([#44](https://github.com/ohheyrj/go-freeagent/issues/44)) ([f6836da](https://github.com/ohheyrj/go-freeagent/commit/f6836da3ea5b43593a8b431a4f50b6d05cb26ef4))
* add delete support across resource packages ([#51](https://github.com/ohheyrj/go-freeagent/issues/51)) ([3ea165c](https://github.com/ohheyrj/go-freeagent/commit/3ea165ca7a134c9437131b5d622a7b0aaf79f725))
* add journal sets and opening balances support ([#48](https://github.com/ohheyrj/go-freeagent/issues/48)) ([6b34932](https://github.com/ohheyrj/go-freeagent/commit/6b34932b454c2cec2962cdcf2b60df8580477c62))
* add missing GET operations across resource packages ([#52](https://github.com/ohheyrj/go-freeagent/issues/52)) ([31950cf](https://github.com/ohheyrj/go-freeagent/commit/31950cf238b294ad6e035a537d6a7e7078933bed))
* add recurring invoice listing and retrieval ([#45](https://github.com/ohheyrj/go-freeagent/issues/45)) ([aba4260](https://github.com/ohheyrj/go-freeagent/commit/aba42601e5415772f87ef903efe5437ce76d69c0))
* add UK payroll support and shared date validation ([#47](https://github.com/ohheyrj/go-freeagent/issues/47)) ([443baa8](https://github.com/ohheyrj/go-freeagent/commit/443baa80341e5e21ff1c2692bccff9c6486d715a))


### Code Refactoring

* rename Go module to github.com/ohheyrj/go-freeagent ([#50](https://github.com/ohheyrj/go-freeagent/issues/50)) ([014ce5e](https://github.com/ohheyrj/go-freeagent/commit/014ce5e2d593c7f110d3ba6cfa376845c3827f76))

## [0.12.0](https://github.com/ohheyrj/go-freeagent/compare/v0.11.0...v0.12.0) (2026-12-20)


### ⚠ BREAKING CHANGES

* standardise resource types and invoice creation
* Pass context.Context first to resource operations, DoRequest, APIRequest, Paginate and ExchangeAuthorizationCode. Update token stores to implement Save(context.Context, freeagent.Tokens) error.
* Client credential fields are no longer exported. Supply credentials through Config and retrieve tokens using Client.Tokens().
* introduce explicit client configuration and consumer-managed authentication
* extract invoices into dedicated package
* extract expenses into dedicated package
* extract timeslips into dedicated package
* extract tasks into dedicated package
* extract projects into dedicated package
* extract attachments into dedicated package
* extract categories into dedicated package
* extract contacts into dedicated package
* extract company into dedicated package
* extract users into dedicated package
* extract tax returns into dedicated package
* extract accounting reports into dedicated package
* extract bank resources into dedicated package
* move shared FreeAgent client to module root
* remove CLI following migration to separate repository

### Bug Fixes

* harden pagination against invalid and excessive response counts ([ec5ed59](https://github.com/ohheyrj/go-freeagent/commit/ec5ed5936db924d7b2331a51b918c9392b0daaf3))
* limit token refresh to one retry per API request ([ef618f2](https://github.com/ohheyrj/go-freeagent/commit/ef618f29ecac088f0a253c2f0515c5e98e1c0dc9))
* standardise resource creation response handling ([2660e19](https://github.com/ohheyrj/go-freeagent/commit/2660e19db2b6a55085f2af1f7be7e15350707f62))
* validate resource IDs and reject incomplete API responses ([48c4f70](https://github.com/ohheyrj/go-freeagent/commit/48c4f70e95445fa7068d48976be47011a86f33c1))


### Code Refactoring

* add context support across the FreeAgent SDK ([79905da](https://github.com/ohheyrj/go-freeagent/commit/79905da38ea0c063e88439b8408cda4df313b7af))
* extract accounting reports into dedicated package ([958a93d](https://github.com/ohheyrj/go-freeagent/commit/958a93df9389dffae7613b2343c3352ce9060095))
* extract attachments into dedicated package ([ee249be](https://github.com/ohheyrj/go-freeagent/commit/ee249bec39d0e5d5c5ede9fc91d0e2c36ea00e4b))
* extract bank resources into dedicated package ([7cb66f9](https://github.com/ohheyrj/go-freeagent/commit/7cb66f976480e594d98b396f1c12e89d1b1b0dfa))
* extract categories into dedicated package ([79982db](https://github.com/ohheyrj/go-freeagent/commit/79982dba5df417c13b5f4549f288632cdada226f))
* extract company into dedicated package ([6392bf5](https://github.com/ohheyrj/go-freeagent/commit/6392bf5751c17d85d735382d3249a6494f4966d2))
* extract contacts into dedicated package ([84a6396](https://github.com/ohheyrj/go-freeagent/commit/84a63961e721bf3010e7cc3a2f86d290262b34e7))
* extract expenses into dedicated package ([85fb481](https://github.com/ohheyrj/go-freeagent/commit/85fb48115c3cf4ff9f7e9d11654134e3fc9cdd5e))
* extract invoices into dedicated package ([31d4017](https://github.com/ohheyrj/go-freeagent/commit/31d4017c4b2de4f262fbe3899210a607d5cc0315))
* extract projects into dedicated package ([a426a0f](https://github.com/ohheyrj/go-freeagent/commit/a426a0fe5f8936e98822c39a760630301952881c))
* extract tasks into dedicated package ([0d12988](https://github.com/ohheyrj/go-freeagent/commit/0d12988965dda7b1ab65cdffcf680217441402ce))
* extract tax returns into dedicated package ([c3bdb0e](https://github.com/ohheyrj/go-freeagent/commit/c3bdb0e030eaa923a23d2665f7dffd537cd6de66))
* extract timeslips into dedicated package ([ca79e0d](https://github.com/ohheyrj/go-freeagent/commit/ca79e0d5b3081c8fb5e6554e8f4d43829613bce5))
* extract users into dedicated package ([a996e98](https://github.com/ohheyrj/go-freeagent/commit/a996e985a94dfa4a048dbb122c6f824c0a01a855))
* harden HTTP requests and encapsulate client credentials ([e003ef4](https://github.com/ohheyrj/go-freeagent/commit/e003ef4902c0568bd8bcfebeab905a37ed46c752))
* introduce explicit client configuration and consumer-managed authentication ([ff169d8](https://github.com/ohheyrj/go-freeagent/commit/ff169d8d0884da5ee33fea92d2fd6f29f92e5c31))
* move shared FreeAgent client to module root ([7ba8e99](https://github.com/ohheyrj/go-freeagent/commit/7ba8e997b48bd6e22e102fb87804a461170c892c))
* remove CLI following migration to separate repository ([740eedc](https://github.com/ohheyrj/go-freeagent/commit/740eedc5b1e8c02777969ca3ddbb950b5f80d1df))
* standardise resource types and invoice creation ([e1ad050](https://github.com/ohheyrj/go-freeagent/commit/e1ad0504af0aeef4787989cb1ab93117b3425d8e))

## [0.11.0](https://github.com/ohheyrj/go-freeagent/compare/v0.10.1...v0.11.0) (2026-12-17)


### Features

* **sdk:** add bank transaction explanation retrieval and expand response model ([#34](https://github.com/ohheyrj/go-freeagent/issues/34)) ([da103fc](https://github.com/ohheyrj/go-freeagent/commit/da103fcdf66b386d1f4ffaac7c77e35c297fbf86))
* **sdk:** add support for listing, retrieving and creating expenses ([#37](https://github.com/ohheyrj/go-freeagent/issues/37)) ([34cbb17](https://github.com/ohheyrj/go-freeagent/commit/34cbb17658a5684749c7e7783008897fd3bab19d))
* **sdk:** download attachment content with a 20 MiB size limit ([#36](https://github.com/ohheyrj/go-freeagent/issues/36)) ([9975f93](https://github.com/ohheyrj/go-freeagent/commit/9975f93a9ebcd5159e86d37a9dd2cea7435bb346))
* **sdk:** retrieve invoice PDFs as raw bytes ([#39](https://github.com/ohheyrj/go-freeagent/issues/39)) ([dbd3cde](https://github.com/ohheyrj/go-freeagent/commit/dbd3cde1d73b9b0f9aad9f8cf1ba2b6d9af6a20c))
* **sdk:** support custom invoice line items and expanded draft invoice creation ([#38](https://github.com/ohheyrj/go-freeagent/issues/38)) ([3dc3dd7](https://github.com/ohheyrj/go-freeagent/commit/3dc3dd73251a5ad4150c7463e94dd7bf04acb721))

## [0.10.1](https://github.com/ohheyrj/go-freeagent/compare/v0.10.0...v0.10.1) (2026-12-16)


### Bug Fixes

* accept numeric company IDs while preserving the string field ([#32](https://github.com/ohheyrj/go-freeagent/issues/32)) ([2c9a5ba](https://github.com/ohheyrj/go-freeagent/commit/2c9a5ba0537cd6ad1f7a5d4c865200e64860e0ed))
* paginate trial balance summaries ([#31](https://github.com/ohheyrj/go-freeagent/issues/31)) ([0fcc2fb](https://github.com/ohheyrj/go-freeagent/commit/0fcc2fbc0b62609cc292fa3a1e0615331b12d2d4))

## [0.10.0](https://github.com/ohheyrj/go-freeagent/compare/v0.9.0...v0.10.0) (2026-12-15)


### Features

* added various read only accounting calls ([#29](https://github.com/ohheyrj/go-freeagent/issues/29)) ([91f4956](https://github.com/ohheyrj/go-freeagent/commit/91f4956699fc7ec96049d2f6eb68ebb98a5ee0f1))
* **freeagent:** add balance sheet API client implementation ([91f4956](https://github.com/ohheyrj/go-freeagent/commit/91f4956699fc7ec96049d2f6eb68ebb98a5ee0f1))
* **freeagent:** add company information and tax timeline API client ([91f4956](https://github.com/ohheyrj/go-freeagent/commit/91f4956699fc7ec96049d2f6eb68ebb98a5ee0f1))
* **profit_loss.go:** add profit and loss summary retrieval from ([91f4956](https://github.com/ohheyrj/go-freeagent/commit/91f4956699fc7ec96049d2f6eb68ebb98a5ee0f1))
* **trial_balance.go:** add trial balance summary retrieval with ([91f4956](https://github.com/ohheyrj/go-freeagent/commit/91f4956699fc7ec96049d2f6eb68ebb98a5ee0f1))

## [0.9.0](https://github.com/ohheyrj/go-freeagent/compare/v0.8.0...v0.9.0) (2026-12-14)


### Features

* add UpdateBankTransactionExplanation and DeleteBankTransactionExplanation methods ([#23](https://github.com/ohheyrj/go-freeagent/issues/23)) ([d679e33](https://github.com/ohheyrj/go-freeagent/commit/d679e33dfdcb9a036b4c03d127a9af08e99fc142))
* added corporation tax return get and list ([#27](https://github.com/ohheyrj/go-freeagent/issues/27)) ([3e495f7](https://github.com/ohheyrj/go-freeagent/commit/3e495f7972e8d1b1703f86fa16a3f1b42d794f2b))
* added self assessment list and get. ([#28](https://github.com/ohheyrj/go-freeagent/issues/28)) ([60ceb4a](https://github.com/ohheyrj/go-freeagent/commit/60ceb4a7b2c284b42c50239d870905b0aeb7ac30))
* added vat return listing and retrival ([#26](https://github.com/ohheyrj/go-freeagent/issues/26)) ([7861af3](https://github.com/ohheyrj/go-freeagent/commit/7861af3711f2c9e705192bf194a621dccb3cfc07))
* **sdk:** add attachment lookup and bank explanation attachment management ([#25](https://github.com/ohheyrj/go-freeagent/issues/25)) ([507b72a](https://github.com/ohheyrj/go-freeagent/commit/507b72a8657bc0a77faea8293e64670226c06afd))

## [0.8.0](https://github.com/ohheyrj/go-freeagent/compare/v0.7.0...v0.8.0) (2026-12-12)


### Features

* **bank_transactions:** add Explanations field to BankTransaction struct to support transaction explanations with review status from API response ([#21](https://github.com/ohheyrj/go-freeagent/issues/21)) ([f4666e6](https://github.com/ohheyrj/go-freeagent/commit/f4666e6474f718e39477d3c49b0261ee37cc5483))

## [0.7.0](https://github.com/ohheyrj/go-freeagent/compare/v0.6.0...v0.7.0) (2026-12-11)


### Features

* **cli:** show bank explanation details and review status ([#20](https://github.com/ohheyrj/go-freeagent/issues/20)) ([53bef12](https://github.com/ohheyrj/go-freeagent/commit/53bef12f3c51c12b94355825905be9c4bea4fc83))
* **sdk:** add read-only contacts support ([#18](https://github.com/ohheyrj/go-freeagent/issues/18)) ([8d0800e](https://github.com/ohheyrj/go-freeagent/commit/8d0800e53a3f1362b61364d8c86648556488642c)), closes [#17](https://github.com/ohheyrj/go-freeagent/issues/17)

## [0.6.0](https://github.com/ohheyrj/go-freeagent/compare/v0.5.0...v0.6.0) (2026-12-10)


### Features

* added categories to SDK and CLI for listing ([#11](https://github.com/ohheyrj/go-freeagent/issues/11)) ([131b824](https://github.com/ohheyrj/go-freeagent/commit/131b8247af7af69125a00a4485307db1860660b0))
* **cmd/bank_accounts:** add explanation-attachments command to list ([acf0aca](https://github.com/ohheyrj/go-freeagent/commit/acf0aca30b7e964357c2e4675040ed35d6d02362))
* **cmd/bank_accounts:** add explanations command to list transaction ([acf0aca](https://github.com/ohheyrj/go-freeagent/commit/acf0aca30b7e964357c2e4675040ed35d6d02362))
* create bank transaction explanations ([#15](https://github.com/ohheyrj/go-freeagent/issues/15)) ([ae41e81](https://github.com/ohheyrj/go-freeagent/commit/ae41e8175564755832903f431359c03e695a64ba))
* fetch transaction details when creating explanations ([#16](https://github.com/ohheyrj/go-freeagent/issues/16)) ([2bca5df](https://github.com/ohheyrj/go-freeagent/commit/2bca5df828d1631da5e556690a40b91cb91c652b))
* **freeagent:** add bank transaction explanations API support ([acf0aca](https://github.com/ohheyrj/go-freeagent/commit/acf0aca30b7e964357c2e4675040ed35d6d02362))
* **freeagent:** add bank transaction explanations API support ([#13](https://github.com/ohheyrj/go-freeagent/issues/13)) ([acf0aca](https://github.com/ohheyrj/go-freeagent/commit/acf0aca30b7e964357c2e4675040ed35d6d02362))

## [0.5.0](https://github.com/ohheyrj/go-freeagent/compare/v0.4.0...v0.5.0) (2026-12-08)


### Features

* **.goreleaser.yml:** add project name and improve release config ([e3fb2e2](https://github.com/ohheyrj/go-freeagent/commit/e3fb2e21cad54609a94d65a1555f1d58cd352f78))
* **.release-please-manifest.json:** add release version manifest ([e3fb2e2](https://github.com/ohheyrj/go-freeagent/commit/e3fb2e21cad54609a94d65a1555f1d58cd352f78))
* add invoice management API client for FreeAgent ([e3fb2e2](https://github.com/ohheyrj/go-freeagent/commit/e3fb2e21cad54609a94d65a1555f1d58cd352f78))
* add invoice management API client for FreeAgent ([#9](https://github.com/ohheyrj/go-freeagent/issues/9)) ([e3fb2e2](https://github.com/ohheyrj/go-freeagent/commit/e3fb2e21cad54609a94d65a1555f1d58cd352f78))
* **cmd/invoices/list.go:** add invoice list command with view filters ([e3fb2e2](https://github.com/ohheyrj/go-freeagent/commit/e3fb2e21cad54609a94d65a1555f1d58cd352f78))
