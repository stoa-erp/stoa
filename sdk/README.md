# Stoa Plugin SDK (MIT Licensed)

Everything inside `sdk/` is licensed under the **MIT License** ([LICENSE](LICENSE)) so third-party developers and agencies can build open-source or commercial plugins for Stoa Marketplace without AGPL-3.0 obligations.

## Extension Tiers

1. **WASM Sandbox (`wazero`):** Business rules, tax calculators, invoice/receipt templates, validation hooks. Single `.wasm` binary + `stoa-plugin.json`, 1-click install, zero container restart.
2. **App Connector (HTTP / gRPC + OAuth + Webhooks):** Heavy vertical modules such as **Stoa POS**, GoFood/GrabFood sync, QRIS/EDC payment gateways, and WhatsApp CRM.

## Reference Manifest

See [examples/efaktur-coretax/stoa-plugin.json](examples/efaktur-coretax/stoa-plugin.json) and the full architecture specification in [../docs/03-plugin-sdk-and-marketplace.md](../docs/03-plugin-sdk-and-marketplace.md).
