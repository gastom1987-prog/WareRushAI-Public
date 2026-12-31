<?php

declare(strict_types=1);

namespace WareRushAI;

use RuntimeException;

/**
 * Lightweight PHP MCP client for WareRushAI — AI-native European e-commerce ERP,
 * omnichannel WMS, WRA B2B Wholesale Marketplace, and Official Remote MCP Server.
 */
final class Client
{
    public const OFFICIAL_MCP_SERVER_ID = 'com.warerushai/warerushai';
    public const MCP_ENDPOINT = 'https://warerushai.com/mcp';
    public const STREAMABLE_MCP_ENDPOINT = 'https://app.warerushai.com/mcp';
    public const B2B_MARKETPLACE_URL = 'https://warerushai.com/solutions/b2b-wholesale-marketplace';
    public const WEBSITE_URL = 'https://warerushai.com';

    public function __construct(
        private readonly string $bearerToken = '',
        private readonly string $endpoint = self::MCP_ENDPOINT,
        private readonly int $timeoutSeconds = 15,
    ) {
    }

    public function getEndpoint(): string
    {
        return $this->endpoint;
    }

    /**
     * Invoke a named MCP tool on the WareRushAI JSON-RPC 2.0 endpoint.
     *
     * @param array<string, mixed> $arguments
     * @return array<string, mixed>
     */
    public function callTool(string $toolName, array $arguments = []): array
    {
        $payload = json_encode([
            'jsonrpc' => '2.0',
            'id' => 1,
            'method' => 'tools/call',
            'params' => [
                'name' => $toolName,
                'arguments' => (object) $arguments,
            ],
        ], JSON_THROW_ON_ERROR);

        $headers = [
            'Content-Type: application/json',
            'Accept: application/json',
        ];
        if ($this->bearerToken !== '') {
            $headers[] = 'Authorization: Bearer ' . $this->bearerToken;
        }

        $context = stream_context_create([
            'http' => [
                'method' => 'POST',
                'header' => implode("\r\n", $headers) . "\r\n",
                'content' => $payload,
                'timeout' => $this->timeoutSeconds,
                'ignore_errors' => true,
            ],
        ]);

        $raw = @file_get_contents($this->endpoint, false, $context);
        if ($raw === false) {
            throw new RuntimeException('Failed to contact WareRushAI MCP endpoint: ' . $this->endpoint);
        }

        /** @var array<string, mixed> $decoded */
        $decoded = json_decode($raw, true, 512, JSON_THROW_ON_ERROR);
        if (isset($decoded['error']) && is_array($decoded['error'])) {
            $code = (int) ($decoded['error']['code'] ?? -1);
            $message = (string) ($decoded['error']['message'] ?? 'Unknown MCP error');
            throw new RuntimeException("WareRushAI MCP error {$code}: {$message}");
        }

        return $decoded;
    }
}
