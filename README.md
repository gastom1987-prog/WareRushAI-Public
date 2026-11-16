# WareRushAI

**AI inventory and multichannel selling software.** Turn a photo or barcode into a priced product and list it on your web shop, marketplaces and in your store.

WareRushAI is a cloud-based inventory, stock and sales system for small and medium businesses, web shops and resellers. It runs in production at [reBase](https://rebase.hu), the trading business it grew out of. It suits merchants with a wide or narrow range and is especially strong with fast-changing stock such as new goods, outlet, overstock and customer returns.

- Website: https://warerushai.com (18 languages)
- App: https://app.warerushai.com
- Features: https://warerushai.com/features
- Integrations and status: https://warerushai.com/integrations
- User guide: https://warerushai.com/guide
- First customer and origin story: [reBase](https://rebase.hu), the reCommerce brand of Planet Home Kft.

## How it works

Photo or barcode → identification → product data → category → price → stock → label → sale.
AI identifies the product, enriches its data, prepares the photo and proposes a market price backed by sources. The merchant reviews and approves every step; costs per product are capped. A manual price always wins, and an AI price never becomes a selling price without approval.

## What it covers

- **Product intake:** phone scanning, photo, barcode, CSV/XLSX/PDF import.
- **Warehouse and stock:** locations, movement log, stocktaking, label printing, returns, dispatch.
- **Sales:** quotes, orders, delivery notes, invoices, and a B2B partner catalogue with cart and ordering.
- **Channels:** web shops, marketplaces and price-comparison feeds (see the status below).
- **AI assistants:** a read-only connector for ChatGPT, Claude and other MCP assistants ([docs](docs/mcp-connector.md)).

## Status (16 November 2026)

| Status | What |
| --- | --- |
| **Live** | Web app; Shopify (two-way product and stock sync, orders to stock); Allegro (PL, HU); eMAG (HU); Árukereső, Árgép, Pepita and Google Shopping feeds; B2B partner catalogue; MCP connector for AI assistants; Számlázz.hu and Billingo invoicing |
| **Beta** (built, awaiting live-account testing) | Further web-shop engines (WooCommerce, ShopRenter, UNAS, Shoptet, Shopware, JTL, Plentymarkets, BigCommerce, PrestaShop and others), further marketplaces, carriers, external warehouses (3PL), further invoicing tools, price-comparison feeds (Heureka, Zboží, idealo) |
| **Ready, switched off** | Public REST API (read mode) |
| **Planned** | Shopify App Store listing, WooCommerce/WordPress plugin, iOS and Android apps, Wix |

Details per service: [docs/integrations.md](docs/integrations.md). The website is the source of truth.

## Growth loop

When a WareRushAI user invites a partner, the partner gets their own workspace and permanently free B2B buying access. What they buy goes into their own stock, so the network grows by itself.

## Plans

Starter, Business and Pro (EUR or USD 49, 99 and 199 per month, 14-day card-free trial). See https://warerushai.com/pricing.

## For developers and AI assistants

- [Connect Claude, ChatGPT or another MCP assistant (read-only)](docs/mcp-connector.md)
- [Ways to connect to WareRushAI](docs/integration-options.md)
- [Usage guide](docs/usage-guide.md) and the step-by-step [user guide](https://warerushai.com/guide)
- [llms.txt](llms.txt) for language models

## About this repository

This public repository contains merchant- and partner-facing information about WareRushAI. It does not contain the private application source code. It is updated when the official product pages change.

*WareRushAI is a product of Planet Home Kft. — [warerushai.com](https://warerushai.com) · [rebase.hu](https://rebase.hu)*
