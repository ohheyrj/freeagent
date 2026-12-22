// Package payroll accesses FreeAgent RTI payroll for UK companies. It requires
// the Tax and Limited Accounting access level.
//
// Use [List] to retrieve periods and payments for a tax year, [Get] to read a
// period's payslips, and [SetPaymentStatus] to update a payment's recorded status.
// The year is the calendar year in which the tax year ends.
package payroll
