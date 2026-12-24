// Package accounting retrieves FreeAgent balance sheets, trial balances and profit and loss summaries.
// Use [GetBalanceSheetOpeningBalances] and [GetTrialBalanceOpeningBalances] for opening figures.
//
// Pass a FreeAgent client to each report function. Use the zero value of
// [BalanceSheetOptions] or [TrialBalanceSummaryOptions] for FreeAgent's
// default reporting dates. Explicit dates use YYYY-MM-DD.
package accounting
