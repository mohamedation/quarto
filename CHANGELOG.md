# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## Unreleased

### Added

- **`Invoice.RoundingAmount` (BT-114)** — document-level rounding so the payable amount can match a checkout total when EN 16931 VAT rounding differs by a few cents. XML emits `RoundingAmount` when it is non-zero; due payable is grand total − prepaid + rounding.

### Changed

- **`zugferd` now generates EN 16931 and XRechnung 3.0 invoices** — MINIMUM and BASIC are removed. The invoice model carries postal addresses, payment means, VAT categories, and 4-decimal quantities/unit prices via `Decimal`. Totals and the VAT breakdown are calculated from the lines. `Invoice.Attach` still writes the PDF/A-3B Factur-X attachment. The cents-only `Amount` type is removed.

### Fixed

- **`AddAbsolute` on a document with only manually added pages now draws on the last of them instead of appending a blank page** — absolutes targeting "the last page" were always handed to the layout engine, which, with no flow content, created a page of its own after the `AddPage` pages, so stamping a barcode onto an imported template (`quarto_document_add_absolute` in the C API) put it on a new page 2. With no flow content they are now laid out against the last manual page and merged into it (resources renamed to avoid collisions, links, named destinations and structure tags preserved); documents with flow content are unchanged.
