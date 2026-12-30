// Package efris is a client for the Uganda Revenue Authority EFRIS
// system-to-system API.
//
// Compatibility is pinned to URA "API Documentation (for system to system
// users)" version 24.0.1. Direct online mode is implemented: the caller
// supplies the registered RSA private key, the client signs requests, and
// T104 supplies the AES session key.
package efris
