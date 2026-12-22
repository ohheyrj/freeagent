// Package journalsets manages FreeAgent journal sets and reads opening balances.
// It requires Tax, Accounting and Users access. A journal set groups entries
// on one date whose signed debit values sum to zero.
//
// A tag allows an application to find its sets with [List]. Tagged sets can
// only be edited through the API, not in the FreeAgent web application.
package journalsets
