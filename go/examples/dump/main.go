// dump is a minimal example of the tally package: open a Tally company
// folder and print a short summary. Build and run it with
// ledgerrescue_ffi.dll next to the resulting .exe (or on PATH):
//
//	go build -o dump.exe .
//	copy ..\..\..\..\target\release\ledgerrescue_ffi.dll .
//	dump.exe "D:\TallyPrimeData.7.0\100058"
package main

import (
	"fmt"
	"os"

	"github.com/Sajith-devnova-io/LedgerRescue/go/tally"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: dump <tally-company-folder>")
		os.Exit(1)
	}

	c, err := tally.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "open:", err)
		os.Exit(1)
	}
	defer c.Close()

	info, err := c.Company()
	if err != nil {
		fmt.Fprintln(os.Stderr, "company:", err)
		os.Exit(1)
	}
	fmt.Printf("Company: %s (%s)\n", info.CompanyName, info.TallyVersion)
	fmt.Printf("Financial year: %s to %s\n", info.FinancialYearFrom, info.FinancialYearTo)

	masters, err := c.Masters()
	if err != nil {
		fmt.Fprintln(os.Stderr, "masters:", err)
		os.Exit(1)
	}
	fmt.Printf("Masters: %d\n", len(masters))

	counts, err := c.VoucherExportCounts()
	if err != nil {
		fmt.Fprintln(os.Stderr, "voucher counts:", err)
		os.Exit(1)
	}
	for _, k := range counts {
		fmt.Printf("  %-12s %d\n", k.Label, k.Count)
	}

	vouchers, err := c.Vouchers()
	if err != nil {
		fmt.Fprintln(os.Stderr, "vouchers:", err)
		os.Exit(1)
	}
	var total float64
	for _, v := range vouchers {
		if v.TotalAmount != nil {
			total += *v.TotalAmount
		}
	}
	fmt.Printf("Vouchers: %d (sum of totals: %.2f)\n", len(vouchers), total)
}
