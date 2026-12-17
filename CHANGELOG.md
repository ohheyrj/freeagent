# Changelog

## [0.11.0](https://github.com/ohheyrj/freeagent/compare/v0.10.1...v0.11.0) (2026-12-17)


### Features

* **sdk:** add bank transaction explanation retrieval and expand response model ([#34](https://github.com/ohheyrj/freeagent/issues/34)) ([da103fc](https://github.com/ohheyrj/freeagent/commit/da103fcdf66b386d1f4ffaac7c77e35c297fbf86))
* **sdk:** add support for listing, retrieving and creating expenses ([#37](https://github.com/ohheyrj/freeagent/issues/37)) ([34cbb17](https://github.com/ohheyrj/freeagent/commit/34cbb17658a5684749c7e7783008897fd3bab19d))
* **sdk:** download attachment content with a 20 MiB size limit ([#36](https://github.com/ohheyrj/freeagent/issues/36)) ([9975f93](https://github.com/ohheyrj/freeagent/commit/9975f93a9ebcd5159e86d37a9dd2cea7435bb346))
* **sdk:** retrieve invoice PDFs as raw bytes ([#39](https://github.com/ohheyrj/freeagent/issues/39)) ([dbd3cde](https://github.com/ohheyrj/freeagent/commit/dbd3cde1d73b9b0f9aad9f8cf1ba2b6d9af6a20c))
* **sdk:** support custom invoice line items and expanded draft invoice creation ([#38](https://github.com/ohheyrj/freeagent/issues/38)) ([3dc3dd7](https://github.com/ohheyrj/freeagent/commit/3dc3dd73251a5ad4150c7463e94dd7bf04acb721))

## [0.10.1](https://github.com/ohheyrj/freeagent/compare/v0.10.0...v0.10.1) (2026-12-16)


### Bug Fixes

* accept numeric company IDs while preserving the string field ([#32](https://github.com/ohheyrj/freeagent/issues/32)) ([2c9a5ba](https://github.com/ohheyrj/freeagent/commit/2c9a5ba0537cd6ad1f7a5d4c865200e64860e0ed))
* paginate trial balance summaries ([#31](https://github.com/ohheyrj/freeagent/issues/31)) ([0fcc2fb](https://github.com/ohheyrj/freeagent/commit/0fcc2fbc0b62609cc292fa3a1e0615331b12d2d4))

## [0.10.0](https://github.com/ohheyrj/freeagent/compare/v0.9.0...v0.10.0) (2026-12-15)


### Features

* added various read only accounting calls ([#29](https://github.com/ohheyrj/freeagent/issues/29)) ([91f4956](https://github.com/ohheyrj/freeagent/commit/91f4956699fc7ec96049d2f6eb68ebb98a5ee0f1))
* **freeagent:** add balance sheet API client implementation ([91f4956](https://github.com/ohheyrj/freeagent/commit/91f4956699fc7ec96049d2f6eb68ebb98a5ee0f1))
* **freeagent:** add company information and tax timeline API client ([91f4956](https://github.com/ohheyrj/freeagent/commit/91f4956699fc7ec96049d2f6eb68ebb98a5ee0f1))
* **profit_loss.go:** add profit and loss summary retrieval from ([91f4956](https://github.com/ohheyrj/freeagent/commit/91f4956699fc7ec96049d2f6eb68ebb98a5ee0f1))
* **trial_balance.go:** add trial balance summary retrieval with ([91f4956](https://github.com/ohheyrj/freeagent/commit/91f4956699fc7ec96049d2f6eb68ebb98a5ee0f1))

## [0.9.0](https://github.com/ohheyrj/freeagent/compare/v0.8.0...v0.9.0) (2026-12-14)


### Features

* add UpdateBankTransactionExplanation and DeleteBankTransactionExplanation methods ([#23](https://github.com/ohheyrj/freeagent/issues/23)) ([d679e33](https://github.com/ohheyrj/freeagent/commit/d679e33dfdcb9a036b4c03d127a9af08e99fc142))
* added corporation tax return get and list ([#27](https://github.com/ohheyrj/freeagent/issues/27)) ([3e495f7](https://github.com/ohheyrj/freeagent/commit/3e495f7972e8d1b1703f86fa16a3f1b42d794f2b))
* added self assessment list and get. ([#28](https://github.com/ohheyrj/freeagent/issues/28)) ([60ceb4a](https://github.com/ohheyrj/freeagent/commit/60ceb4a7b2c284b42c50239d870905b0aeb7ac30))
* added vat return listing and retrival ([#26](https://github.com/ohheyrj/freeagent/issues/26)) ([7861af3](https://github.com/ohheyrj/freeagent/commit/7861af3711f2c9e705192bf194a621dccb3cfc07))
* **sdk:** add attachment lookup and bank explanation attachment management ([#25](https://github.com/ohheyrj/freeagent/issues/25)) ([507b72a](https://github.com/ohheyrj/freeagent/commit/507b72a8657bc0a77faea8293e64670226c06afd))

## [0.8.0](https://github.com/ohheyrj/freeagent/compare/v0.7.0...v0.8.0) (2026-12-12)


### Features

* **bank_transactions:** add Explanations field to BankTransaction struct to support transaction explanations with review status from API response ([#21](https://github.com/ohheyrj/freeagent/issues/21)) ([f4666e6](https://github.com/ohheyrj/freeagent/commit/f4666e6474f718e39477d3c49b0261ee37cc5483))

## [0.7.0](https://github.com/ohheyrj/freeagent/compare/v0.6.0...v0.7.0) (2026-12-11)


### Features

* **cli:** show bank explanation details and review status ([#20](https://github.com/ohheyrj/freeagent/issues/20)) ([53bef12](https://github.com/ohheyrj/freeagent/commit/53bef12f3c51c12b94355825905be9c4bea4fc83))
* **sdk:** add read-only contacts support ([#18](https://github.com/ohheyrj/freeagent/issues/18)) ([8d0800e](https://github.com/ohheyrj/freeagent/commit/8d0800e53a3f1362b61364d8c86648556488642c)), closes [#17](https://github.com/ohheyrj/freeagent/issues/17)

## [0.6.0](https://github.com/ohheyrj/freeagent/compare/v0.5.0...v0.6.0) (2026-12-10)


### Features

* added categories to SDK and CLI for listing ([#11](https://github.com/ohheyrj/freeagent/issues/11)) ([131b824](https://github.com/ohheyrj/freeagent/commit/131b8247af7af69125a00a4485307db1860660b0))
* **cmd/bank_accounts:** add explanation-attachments command to list ([acf0aca](https://github.com/ohheyrj/freeagent/commit/acf0aca30b7e964357c2e4675040ed35d6d02362))
* **cmd/bank_accounts:** add explanations command to list transaction ([acf0aca](https://github.com/ohheyrj/freeagent/commit/acf0aca30b7e964357c2e4675040ed35d6d02362))
* create bank transaction explanations ([#15](https://github.com/ohheyrj/freeagent/issues/15)) ([ae41e81](https://github.com/ohheyrj/freeagent/commit/ae41e8175564755832903f431359c03e695a64ba))
* fetch transaction details when creating explanations ([#16](https://github.com/ohheyrj/freeagent/issues/16)) ([2bca5df](https://github.com/ohheyrj/freeagent/commit/2bca5df828d1631da5e556690a40b91cb91c652b))
* **freeagent:** add bank transaction explanations API support ([acf0aca](https://github.com/ohheyrj/freeagent/commit/acf0aca30b7e964357c2e4675040ed35d6d02362))
* **freeagent:** add bank transaction explanations API support ([#13](https://github.com/ohheyrj/freeagent/issues/13)) ([acf0aca](https://github.com/ohheyrj/freeagent/commit/acf0aca30b7e964357c2e4675040ed35d6d02362))

## [0.5.0](https://github.com/ohheyrj/freeagent/compare/v0.4.0...v0.5.0) (2026-12-08)


### Features

* **.goreleaser.yml:** add project name and improve release config ([e3fb2e2](https://github.com/ohheyrj/freeagent/commit/e3fb2e21cad54609a94d65a1555f1d58cd352f78))
* **.release-please-manifest.json:** add release version manifest ([e3fb2e2](https://github.com/ohheyrj/freeagent/commit/e3fb2e21cad54609a94d65a1555f1d58cd352f78))
* add invoice management API client for FreeAgent ([e3fb2e2](https://github.com/ohheyrj/freeagent/commit/e3fb2e21cad54609a94d65a1555f1d58cd352f78))
* add invoice management API client for FreeAgent ([#9](https://github.com/ohheyrj/freeagent/issues/9)) ([e3fb2e2](https://github.com/ohheyrj/freeagent/commit/e3fb2e21cad54609a94d65a1555f1d58cd352f78))
* **cmd/invoices/list.go:** add invoice list command with view filters ([e3fb2e2](https://github.com/ohheyrj/freeagent/commit/e3fb2e21cad54609a94d65a1555f1d58cd352f78))
