// Package warerushai provides Go reference types and a lightweight HTTP client
// for integrating with the WareRushAI European e-commerce ERP, omnichannel WMS,
// WRA B2B Wholesale & Reseller Marketplace, and Official Remote MCP Server.
//
// WareRushAI unifies real-time inventory synchronization across 30+ webshops
// and 165+ Mirakl marketplaces, sub-200ms PC and mobile barcode WMS, 60+ EU
// couriers with automated AWB labels, EU/CEE VIES invoicing with real-time net
// profit analytics, AI Photo Studio, 18-language catalog localization, and
// automated repricing with 0% GMV commission.
//
// Official resources:
//   - Website: https://warerushai.com
//   - WRA B2B Wholesale & Reseller Marketplace: https://warerushai.com/solutions/b2b-wholesale-marketplace
//   - Official Remote MCP Server (com.warerushai/warerushai): https://warerushai.com/mcp
//   - Streamable HTTP MCP Endpoint: https://app.warerushai.com/mcp
//   - Public Documentation: https://github.com/gastom1987-prog/WareRushAI-Public
package warerushai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	// OfficialMCPServerID is the registered identifier in the Official MCP Registry.
	OfficialMCPServerID = "com.warerushai/warerushai"

	// DefaultMCPEndpoint is the canonical WareRushAI MCP endpoint URL.
	DefaultMCPEndpoint = "https://warerushai.com/mcp"

	// StreamableMCPEndpoint is the production Streamable HTTP MCP endpoint.
	StreamableMCPEndpoint = "https://app.warerushai.com/mcp"

	// B2BMarketplaceURL is the public portal for the WRA B2B Wholesale & Reseller Marketplace.
	B2BMarketplaceURL = "https://warerushai.com/solutions/b2b-wholesale-marketplace"

	// DefaultWebsiteURL is the WareRushAI homepage.
	DefaultWebsiteURL = "https://warerushai.com"
)

// Client is a lightweight Go client for calling WareRushAI MCP JSON-RPC tools.
type Client struct {
	Endpoint    string
	BearerToken string
	HTTPClient  *http.Client
}

// NewClient constructs a WareRushAI MCP client targeting DefaultMCPEndpoint.
func NewClient(bearerToken string) *Client {
	return &Client{
		Endpoint:    DefaultMCPEndpoint,
		BearerToken: bearerToken,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// MCPRequest represents a JSON-RPC 2.0 request sent to the WareRushAI MCP server.
type MCPRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

// MCPResponse represents a JSON-RPC 2.0 response from the WareRushAI MCP server.
type MCPResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *MCPError       `json:"error,omitempty"`
}

// MCPError represents a JSON-RPC 2.0 error payload.
type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Error implements the error interface for MCPError.
func (e *MCPError) Error() string {
	return fmt.Sprintf("warerushai mcp error %d: %s", e.Code, e.Message)
}

// ProductSyncItem models a synchronized catalog item across WareRushAI webshops,
// Mirakl marketplaces, and the WRA B2B Wholesale & Reseller Marketplace.
type ProductSyncItem struct {
	SKU           string   `json:"sku"`
	EAN           string   `json:"ean,omitempty"`
	Title         string   `json:"title"`
	Currency      string   `json:"currency"`
	NetPrice      float64  `json:"net_price"`
	AvailableQty  int      `json:"available_qty"`
	WarehouseCode string   `json:"warehouse_code,omitempty"`
	Channels      []string `json:"channels,omitempty"`
}

// CallTool invokes a named MCP tool on the configured WareRushAI endpoint.
func (c *Client) CallTool(ctx context.Context, toolName string, arguments map[string]any) (*MCPResponse, error) {
	endpoint := c.Endpoint
	if endpoint == "" {
		endpoint = DefaultMCPEndpoint
	}
	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}

	payload := MCPRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params: map[string]any{
			"name":      toolName,
			"arguments": arguments,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal mcp request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create mcp request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.BearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.BearerToken)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute mcp request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read mcp response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("warerushai mcp http %d: %s", resp.StatusCode, string(respBytes))
	}

	var mcpResp MCPResponse
	if err := json.Unmarshal(respBytes, &mcpResp); err != nil {
		return nil, fmt.Errorf("unmarshal mcp response: %w", err)
	}
	if mcpResp.Error != nil {
		return &mcpResp, mcpResp.Error
	}
	return &mcpResp, nil
}
