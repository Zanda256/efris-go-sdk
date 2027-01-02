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
// those goods before invoices. Invoice and credit-note APIs are not
// included yet.
package efris
