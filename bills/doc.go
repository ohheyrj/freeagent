// Package bills lists, retrieves, creates, updates and deletes FreeAgent supplier
// bills and refunds. Set [ListOptions.NestedBillItems] to include line items
// without fetching each bill separately.
//
// [Get], [Update] and [Delete] take internal numeric bill IDs, not supplier
// references. In write requests, identify related resources by URL using
// the client's ResourceURL method.
package bills
