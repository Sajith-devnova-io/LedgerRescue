<div align="center">

# LedgerRescue

**A read-only recovery and inspection tool for TallyPrime / Tally.ERP 9 company data.**

Open a Tally company folder straight off disk - no Tally license, no ODBC, no
server - and browse every ledger, voucher, stock item and company setting in
a clean, searchable grid. Export it all to TallyPrime-importable Excel.

[![Platform](https://img.shields.io/badge/platform-Windows-0078D6?logo=windows&logoColor=white)](#desktop-app-windows)
[![Go library](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&logoColor=white)](#go-library)
[![Read only](https://img.shields.io/badge/mode-read--only-2ea44f)](#)
[![License](https://img.shields.io/badge/license-see%20LICENSE-lightgrey)](LICENSE)

[Desktop app](#desktop-app-windows) · [Go library](#go-library) · [Screenshots](#screenshots) · [FAQ](#faq)

![LedgerRescue demo](screenshots/demo.gif)

</div>

---

## What it does

- Reads `Company.1800` / `.900`, `Manager.*` (masters) and `TranMgr.*`
  (vouchers) directly - the same files Tally itself writes - and decodes them
  without needing Tally installed.
- Shows company details, every master (ledgers, groups, stock items, cost
  centres, units, godowns...) and every voucher (with its ledger, inventory,
  bill, bank and cost-centre lines), in a searchable, sortable grid.
- Exports masters and vouchers to **TallyPrime-importable Excel** files, so
  recovered data can be brought straight back into a fresh TallyPrime company.
- **Never writes to the original data.** Every file is opened for reading
  only, from the first byte to the last.

Both the desktop app and the Go library are powered by the same compiled
decoding engine - the engine's own source is not published (see
[What's not here](#whats-not-here)).

## Desktop app (Windows)

[`installer/`](installer) has the Windows installer. Download
`LedgerRescue_x.x.x_x64-setup.exe`, run it, and launch LedgerRescue from the
Start menu. Point it at a Tally company folder (one containing
`Company.1800` or `Company.900`) or a folder holding several of them.

> Windows SmartScreen may warn about an unrecognized app on first run (the
> installer isn't code-signed yet). Choose **More info > Run anyway** if you
> trust the source you downloaded it from.

## Go library

[`go/`](go) is `github.com/Sajith-devnova-io/LedgerRescue/go`: a pure-Go
package (no cgo, no C compiler needed - plain `go build` works) that reads a
Tally company folder and hands it to your own program as plain Go structs:
company details, every master, every voucher with its full line detail, and
Excel export. Build anything on top of it - a sync job, a report generator,
a web dashboard, your own recovery tool.

### Install

```powershell
go get github.com/Sajith-devnova-io/LedgerRescue/go/tally
```

Then copy [`go/dll/windows_amd64/ledgerrescue_ffi.dll`](go/dll/windows_amd64)
next to your program's `.exe` (Windows looks there first) or put it on
`PATH`. That DLL is the compiled engine both this library and the desktop
app run on - see [What's not here](#whats-not-here).

### Quick start

```go
package main

import (
	"fmt"
	"github.com/Sajith-devnova-io/LedgerRescue/go/tally"
)

func main() {
	// Find every Tally company under a folder.
	companies, _ := tally.DiscoverCompanies(`C:\TallyData`)
	for _, c := range companies {
		fmt.Println(c.CompanyName, c.RelPath)
	}

	// Open one company, read its details.
	c, err := tally.Open(`C:\TallyData\100058`)
	if err != nil {
		panic(err)
	}
	defer c.Close()

	info, _ := c.Company()
	masters, _ := c.Masters()
	vouchers, _ := c.Vouchers()
	fmt.Printf("%s (%s): %d masters, %d vouchers\n",
		info.CompanyName, info.TallyVersion, len(masters), len(vouchers))

	// Write every voucher to TallyPrime-importable Excel.
	c.ExportVouchersExcel(`C:\out`,
		[]string{tally.KindAccounting, tally.KindInventory, tally.KindOrder, tally.KindPayroll},
		true, true)
}
```

Real output, run against a sample company:

```
DEMO COMPANY PVT LTD - KERALA (TallyPrime Edit Log - 7.1): 1548 masters, 2074 vouchers
```

### API reference

| Function | Returns |
|---|---|
| `DiscoverCompanies(root)` | every Tally company folder found under `root` |
| `Open(folderPath)` / `(*Opened).Close()` | opens / releases one company |
| `(*Opened).Company()` | name, address, GSTIN, financial year, F11 features |
| `(*Opened).Masters()` | every ledger, group, stock item, unit, cost centre... |
| `(*Opened).Vouchers()` | every voucher, with its full line detail (below) |
| `(*Opened).Dataset()` | company + masters + vouchers in one call |
| `(*Opened).VoucherExportCounts()` | voucher counts by kind (accounting/inventory/order/payroll) |
| `(*Opened).ExportVouchersExcel(folder, kinds, separate, combined)` | writes TallyPrime-importable `.xlsx` files |
| `Version()` / `LastError()` | library version / why the last call failed |

### What you get back

- **Company**: name, mailing name, address, state/country, email, GSTIN,
  Tally version, financial year, books-from date, and every F11 feature
  switched on.
- **Master**: record id, type (`LEDGER`, `GROUP`, `STKITEM`, `UNIT`,
  `CSTCTR`...), name, parent, opening balance, GUID.
- **Voucher**: date, type, number, reference, party, narration, debit/credit
  totals, plus every line:
  - **Ledger lines** - amount, Dr/Cr, GST class and rate, bill allocations,
    cost centres.
  - **Inventory lines** - item, quantity, rate, amount, batch, godown,
    order/tracking number.
  - **Bill**, **bank** and **cost-centre** allocations, each with their own
    amounts and references.

See [`go/README.md`](go/README.md) for the full field-by-field type
reference and [`go/examples/dump`](go/examples/dump) for this runnable
example.

## Screenshots

| Company overview | Masters |
|:---:|:---:|
| ![Company overview](screenshots/01-overview.png) | ![Masters grid](screenshots/02-masters.png) |

| Vouchers | Voucher detail |
|:---:|:---:|
| ![Vouchers grid](screenshots/04-vouchers.png) | ![Voucher ledger/inventory entries](screenshots/05-voucher-detail.png) |

<details>
<summary>Master detail (sub-collections)</summary>

![Master detail with GST/language sub-collections](screenshots/03-master-detail.png)

</details>

## What's not here

The decoding engine's source (the TSDF page format, the TLV field decoder,
and Tally's internal field-id tables) is kept private. This repository only
ever receives compiled builds of it - the Go library calls the compiled DLL,
and the desktop installer has it built in.

## FAQ

**Does this need Tally installed?** No. It reads the raw data files Tally
itself wrote; Tally doesn't need to be running, licensed, or even installed.

**Can it damage my Tally data?** No - every file is opened read-only.
Nothing LedgerRescue does can write to, lock, or corrupt your original data.

**Which Tally versions does it read?** TallyPrime (`.1800` files) and
Tally.ERP 9 (`.900` files).

**Can I use the Go library from another language?** Not directly today -
`ledgerrescue_ffi.dll` is a plain C ABI, so bindings for other languages are
possible, but only the Go package is published here.

## License

See [LICENSE](LICENSE) for the terms covering the contents of this
repository (the Go library source, and the compiled binaries).
