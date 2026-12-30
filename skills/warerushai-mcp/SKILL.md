---
name: warerushai-mcp
description: Connect to and query WareRushAI inventory, product catalog, warehouses, marketplace listing issues, and open orders via the remote MCP server (https://app.warerushai.com/mcp).
---

# WareRushAI MCP Connector Skill

Use this skill when a merchant wants to inspect their WareRushAI catalog, stock levels across warehouses, missing product fields, marketplace listing issues, or open/unfulfilled orders.

## Connection

- **Remote MCP Endpoint (Streamable HTTP):** `https://app.warerushai.com/mcp`
- **Authentication:** OAuth 2.1 with Dynamic Client Registration (DCR) and PKCE (`S256`)
- **Discovery:**
  - Server Card: `https://app.warerushai.com/.well-known/mcp/server-card.json`
  - Protected Resource Metadata: `https://app.warerushai.com/.well-known/oauth-protected-resource`
- **Documentation:** `https://warerushai.com/guide/developers-mcp-connector`

## Capabilities (Read-Only)

All 8 public tools are account-scoped and read-only (`readOnlyHint: true`). They do not modify prices, stock quantities, products, or orders:

1. Account details
2. Warehouse list
3. Inventory summary across warehouses
4. Product catalog search
5. Product detail lookup
6. Missing product fields / data quality check
7. Marketplace & channel listing issues
8. Open / unfulfilled orders

## Guidelines

- Always connect via the user's authorized OAuth 2.1 session; never ask users to paste raw API secrets or passwords into chat.
- If the user asks to edit prices, adjust stock, or modify orders, clearly state that the WareRushAI MCP connector is currently read-only and direct them to `https://app.warerushai.com`.
