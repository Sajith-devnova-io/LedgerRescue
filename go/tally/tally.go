//go:build windows

package tally

import (
	"encoding/json"
	"fmt"
	"runtime"
	"strings"
)

// Company is read-only and backed by a Tally company folder that was only
// ever opened for reading; closing it (Close) frees the memory this package
// holds, but never touches the original Tally files.
type Opened struct {
	handle uintptr
}

func wrapErr(context string) error {
	if msg := LastError(); msg != "" {
		return fmt.Errorf("tally: %s: %s", context, msg)
	}
	return fmt.Errorf("tally: %s", context)
}

// DiscoverCompanies finds every Tally company folder (one with Company.1800
// or Company.900) under root, searched recursively.
func DiscoverCompanies(root string) ([]CompanyFolder, error) {
	if err := loadDLL(); err != nil {
		return nil, err
	}
	ptr, b := cString(root)
	runtime.KeepAlive(b)
	r, _, _ := procDiscover.Call(uintptr(ptr))
	s := takeCString(r)
	if s == "" {
		return nil, wrapErr("discovering companies under " + root)
	}
	var out []CompanyFolder
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil, fmt.Errorf("tally: decoding company list: %w", err)
	}
	return out, nil
}

// Open reads and fully decodes one Tally company folder: Company.1800/.900,
// its Manager.* masters and TranMgr.* vouchers. A large company (100k+
// vouchers) can take tens of seconds; call it once and keep the *Opened
// handle rather than reopening per query. Call Close when done with it.
func Open(folderPath string) (*Opened, error) {
	if err := loadDLL(); err != nil {
		return nil, err
	}
	ptr, b := cString(folderPath)
	runtime.KeepAlive(b)
	h, _, _ := procOpen.Call(uintptr(ptr))
	if h == 0 {
		return nil, wrapErr("opening " + folderPath)
	}
	return &Opened{handle: h}, nil
}

// Close releases the memory this handle holds. Safe to call once; using the
// handle afterwards is undefined behaviour, same as any C API.
func (o *Opened) Close() {
	if o == nil || o.handle == 0 {
		return
	}
	procClose.Call(o.handle)
	o.handle = 0
}

// Company returns the opened company's own details (name, address, GSTIN,
// financial year, F11 features...).
func (o *Opened) Company() (Company, error) {
	var c Company
	r, _, _ := procCompanyJSON.Call(o.handle)
	s := takeCString(r)
	if s == "" {
		return c, wrapErr("reading company details")
	}
	err := json.Unmarshal([]byte(s), &c)
	return c, err
}

// Masters returns every master record (ledgers, groups, stock items, units,
// cost centres, godowns...).
func (o *Opened) Masters() ([]Master, error) {
	r, _, _ := procMastersJSON.Call(o.handle)
	s := takeCString(r)
	if s == "" {
		return nil, wrapErr("reading masters")
	}
	var out []Master
	err := json.Unmarshal([]byte(s), &out)
	return out, err
}

// Vouchers returns every voucher, with its ledger / inventory / bill / bank /
// cost-centre lines. This can be a large result for a company with many
// vouchers; call once and keep it rather than re-decoding.
func (o *Opened) Vouchers() ([]Voucher, error) {
	r, _, _ := procVouchersJSON.Call(o.handle)
	s := takeCString(r)
	if s == "" {
		return nil, wrapErr("reading vouchers")
	}
	var out []Voucher
	err := json.Unmarshal([]byte(s), &out)
	return out, err
}

// Dataset returns everything Open decoded (company + masters + vouchers +
// file list) in one call. For a large company, prefer the separate Masters /
// Vouchers calls if you only need one part.
func (o *Opened) Dataset() (Dataset, error) {
	var d Dataset
	r, _, _ := procDatasetJSON.Call(o.handle)
	s := takeCString(r)
	if s == "" {
		return d, wrapErr("reading dataset")
	}
	err := json.Unmarshal([]byte(s), &d)
	return d, err
}

// VoucherExportCounts returns how many vouchers of each kind (accounting /
// inventory / order / payroll) this company has.
func (o *Opened) VoucherExportCounts() ([]KindCount, error) {
	r, _, _ := procCountsJSON.Call(o.handle)
	s := takeCString(r)
	if s == "" {
		return nil, wrapErr("reading voucher counts")
	}
	var out []KindCount
	err := json.Unmarshal([]byte(s), &out)
	return out, err
}

// ExportVouchersExcel writes the vouchers as TallyPrime-importable Excel
// files into outFolder. kinds picks from KindAccounting, KindInventory,
// KindOrder, KindPayroll. separate writes one file per kind; combined also
// writes one All_Vouchers.xlsx.
func (o *Opened) ExportVouchersExcel(outFolder string, kinds []string, separate, combined bool) ([]ExportedFile, error) {
	outPtr, outB := cString(outFolder)
	kindsPtr, kindsB := cString(strings.Join(kinds, ","))
	runtime.KeepAlive(outB)
	runtime.KeepAlive(kindsB)
	sep, comb := uintptr(0), uintptr(0)
	if separate {
		sep = 1
	}
	if combined {
		comb = 1
	}
	r, _, _ := procExportVouchers.Call(o.handle, uintptr(outPtr), uintptr(kindsPtr), sep, comb)
	s := takeCString(r)
	if s == "" {
		return nil, wrapErr("exporting vouchers to " + outFolder)
	}
	var out []ExportedFile
	err := json.Unmarshal([]byte(s), &out)
	return out, err
}
