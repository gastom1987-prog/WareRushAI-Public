# WareRushAI integrations

Status as of 16 November 2026. The website is the source of truth for current availability, geographic coverage and service-specific behavior: https://warerushai.com/integrations

Every integration uses the merchant's own account (bring your own key). Only finished products are published; incomplete ones stay as hidden drafts.

## Live

| Service | What it does |
| --- | --- |
| Shopify | Two-way synchronization of products, collections, images, stock and orders; orders flow into stock and warehouse workflows. |
| Allegro (PL, HU) | Offers with category and required parameters prepared by the AI, price and stock updates, orders. |
| eMAG (HU) | Offers, stock and orders with the merchant's eMAG account. |
| Árukereső, Árgép, Pepita | Product feeds with price and stock; only new, finished products with a valid barcode are included. |
| Google Shopping | Product feed for Google Search and the Shopping tab, with Merchant Center checks. |
| B2B partner catalogue | Partners browse the catalogue, use a cart and place orders, with customer-group pricing. |
| ChatGPT, Claude (MCP connector) | Read-only questions about stock, products and orders, with secure sign-in (OAuth 2.1). See [mcp-connector.md](mcp-connector.md). |
| Számlázz.hu, Billingo | Invoices, cancellations and PDFs from store and online sales, with the merchant's own invoicing account. |

## Beta (built, live-account testing still ahead)

| Category | Services |
| --- | --- |
| Web shops | WooCommerce, ShopRenter, UNAS, Shoptet, Shopware, Gambio, JTL, Plentymarkets, Shoper, IdoSell, Upgates, Tiendanube, CCV Shop, Lightspeed, BigCommerce, Adobe Commerce, Square, Squarespace, Ecwid, OpenCart, CS-Cart, PrestaShop, Odoo |
| Marketplaces | Alza, Back Market, bol.com, Etsy, Fyndiq, Kaufland, Octopia, OnBuy, Otto, refurbed, SHEIN, Temu, TikTok Shop, Trendyol, Walmart, and Mirakl-based marketplaces |
| Carriers | GLS, DPD, MPL, Foxpost, Packeta, Sameday, InPost, EasyPost, Sendcloud, Shippo, USPS, ShipEngine |
| External warehouses | ShipBob, Byrd, a generic CSV connector for any warehouse |
| Invoicing | Lexware, sevDesk, Fakturownia, Fatture in Cloud, QuickBooks, Xero, Holded, Moneybird, Pennylane, FreeAgent, wFirma, inFakt, Fakturoid, SmartBill, Oblio, Fortnox and more |
| Price comparison | Heureka, Zboží, idealo |

Beta services are marked as beta in the app until they have been tested end to end with a real customer account.

## Ready, switched off

- Public REST API (read mode), intended for Zapier, Make, n8n and custom integrations.

## Planned

- Shopify App Store listing, WooCommerce/WordPress plugin, Wix, Fulfilment by eMAG, further 3PLs, iOS and Android apps, a point of sale (in development).

## Requesting another integration

Systems with an official API (ERP, local carriers, custom web shops) can be requested at api@warerushai.com.
