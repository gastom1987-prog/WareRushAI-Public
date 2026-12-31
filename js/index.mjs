/**
 * Lightweight JavaScript (ESM) MCP client & metadata for WareRushAI —
 * AI-native European e-commerce ERP, omnichannel WMS, WRA B2B Wholesale
 * Marketplace, and Official Remote MCP Server.
 */

export const OFFICIAL_MCP_SERVER_ID = 'com.warerushai/warerushai';
export const DEFAULT_MCP_ENDPOINT = 'https://warerushai.com/mcp';
export const STREAMABLE_MCP_ENDPOINT = 'https://app.warerushai.com/mcp';
export const B2B_MARKETPLACE_URL = 'https://warerushai.com/solutions/b2b-wholesale-marketplace';
export const WEBSITE_URL = 'https://warerushai.com';

export class WareRushAIClient {
  /**
   * @param {object} [options]
   * @param {string} [options.bearerToken='']
   * @param {string} [options.endpoint=DEFAULT_MCP_ENDPOINT]
   * @param {number} [options.timeoutMs=15000]
   */
  constructor({
    bearerToken = '',
    endpoint = DEFAULT_MCP_ENDPOINT,
    timeoutMs = 15000,
  } = {}) {
    this.bearerToken = bearerToken;
    this.endpoint = endpoint;
    this.timeoutMs = timeoutMs;
  }

  /**
   * Invoke a named MCP tool on the WareRushAI JSON-RPC 2.0 endpoint.
   *
   * @param {string} toolName
   * @param {Record<string, unknown>} [toolArgs={}]
   * @returns {Promise<Record<string, unknown>>}
   */
  async callTool(toolName, toolArgs = {}) {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), this.timeoutMs);

    const headers = {
      'Content-Type': 'application/json',
      Accept: 'application/json',
    };
    if (this.bearerToken) {
      headers.Authorization = `Bearer ${this.bearerToken}`;
    }

    try {
      const response = await fetch(this.endpoint, {
        method: 'POST',
        headers,
        body: JSON.stringify({
          jsonrpc: '2.0',
          id: 1,
          method: 'tools/call',
          params: {
            name: toolName,
            arguments: toolArgs,
          },
        }),
        signal: controller.signal,
      });

      const text = await response.text();
      if (!response.ok) {
        throw new Error(`WareRushAI MCP HTTP ${response.status}: ${text}`);
      }

      const data = JSON.parse(text);
      if (data?.error) {
        throw new Error(
          `WareRushAI MCP error ${data.error.code ?? -1}: ${data.error.message ?? 'Unknown error'}`
        );
      }
      return data;
    } finally {
      clearTimeout(timer);
    }
  }
}

export default WareRushAIClient;
