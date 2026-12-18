// Package accounting retrieves FreeAgent balance sheets, profit and loss
// summaries, and trial balances.
//
// Pass a FreeAgent client to each report function. Use the zero value of
// [GetBalanceSheetOptions] or [TrialBalanceSummaryOptions] for FreeAgent's
// default reporting dates. Explicit dates use YYYY-MM-DD.
package accounting
