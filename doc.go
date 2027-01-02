// Package efris is a client for the Uganda Revenue Authority EFRIS
// system-to-system API.
//
// Compatibility is pinned to URA "API Documentation (for system to system
// users)" version 24.0.1. Direct online mode is implemented: the caller
// supplies the registered RSA private key, the client signs requests, and
// T104 supplies the AES session key.
//
// Setup uses ServerTime (T101), RefreshAESKey (T104), and Login (T103).
// Dictionary.Get (T115) and Lookups.Taxpayer (T119) reuse Call.
// Goods.Register and Goods.Update (T130), Goods.List (T127), and
// Goods.ByCode (T144) maintain the catalogue later invoice lines match.
// Stock.Quantity (T128), Stock.Increase, and Stock.Reduce (T131) stock
// those goods before invoices.
//
// Invoices.Issue (T109) uploads one online invoice, receipt, or debit note.
// Invoices.List (T106) and Invoices.Details (T108) read issued documents.
// Callers compute line totals, tax details, and summary amounts, and pass
// them as exact decimal strings. Issue is never retried after a timeout or
// HTTP 5xx. Credit-note APIs and batch upload are not included yet.
package efris
