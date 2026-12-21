package model

// TokenKind is what issued a token, the kind column of
// phpfront/app/modules/mcp/schema/user_auth_token_kind.up.sql.
//
// Signing a request reads a token by its hash alone, so every kind signs in
// the same way and for as long as its expiry says.
type TokenKind = string

// The kinds of token a client signs requests with.
const (
	// TokenCLI is a token `task-ui token` wrote: it never expires.
	TokenCLI TokenKind = ""
	// TokenMCP is a legacy MCP token: it expires and MCP turned off revokes it.
	TokenMCP TokenKind = "mcp"
)
