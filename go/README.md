# ledgerrescue-go

A pure-Go client for `ledgerrescue_ffi.dll`, the compiled, read-only reader for
TallyPrime / Tally.ERP 9 (`.1800` / `.900`) company databases.

```go
import "github.com/Sajith-devnova-io/LedgerRescue/go/tally"

c, err := tally.Open(`C:\TallyData\100058`)
if err != nil { ... }
defer c.Close()

info, _ := c.Company()
vouchers, _ := c.Vouchers()
_, _ = c.ExportVouchersExcel(`C:\out`, []string{tally.KindAccounting, tally.KindInventory}, true, true)
```

## What this is

- **No cgo, no C compiler needed.** `go build` just works. The package talks
  to the DLL through Go's own `syscall` package (`LoadLibrary` /
  `GetProcAddress`), the same mechanism `golang.org/x/sys/windows` uses.
- **The DLL is already included**, at
  [`dll/windows_amd64/ledgerrescue_ffi.dll`](dll/windows_amd64). Copy it next
  to your program's `.exe` (Windows' own loader searches there first) or put
  it on `PATH`. There is no source to build it from in this repository - see
  the top-level [README](../README.md) for why.
- **Windows only, for now.**
- **Read-only.** Nothing here, or in the DLL, ever writes to the original
  Tally data files.

## Quick local test

Point the package at a specific copy of the DLL with an environment
variable, instead of relying on Windows' default search order:

```powershell
$env:LEDGERRESCUE_DLL = "$PWD\dll\windows_amd64\ledgerrescue_ffi.dll"
go run ./examples/dump "C:\TallyData\100058"
```

## API surface

See [`tally/tally.go`](tally/tally.go) and [`tally/types.go`](tally/types.go)
for the full, documented API: `DiscoverCompanies`, `Open`/`Close`,
`Company`, `Masters`, `Vouchers`, `Dataset`, `VoucherExportCounts`,
`ExportVouchersExcel`, plus `Version`/`LastError`.

## Example

[`examples/dump/main.go`](examples/dump/main.go) opens a company and prints a
short summary - company details, master count, voucher counts by kind, and
the sum of every voucher's total.
