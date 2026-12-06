package tally

// CompanyFolder is one Tally company folder found while scanning a root
// directory (see DiscoverCompanies).
type CompanyFolder struct {
	FolderPath   string `json:"folder_path"`
	RelPath      string `json:"rel_path"`
	CompanyName  string `json:"company_name"`
	TallyVersion string `json:"tally_version"`
	HasMasters   bool   `json:"has_masters"`
	HasVouchers  bool   `json:"has_vouchers"`
	FileCount    int    `json:"file_count"`
}

// CompanyFlag is one F11 feature switch or statutory option read from the company.
type CompanyFlag struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Value    string `json:"value"`
}

// Company holds the opened company's own details.
type Company struct {
	CompanyName       string        `json:"company_name"`
	MailingName       string        `json:"mailing_name"`
	Address           []string      `json:"address"`
	State             string        `json:"state"`
	Country           string        `json:"country"`
	Email             string        `json:"email"`
	GUID              string        `json:"guid"`
	TallyVersion      string        `json:"tally_version"`
	FinancialYearFrom string        `json:"financial_year_from"`
	BooksFrom         string        `json:"books_from"`
	FinancialYearTo   string        `json:"financial_year_to"`
	NativeName        string        `json:"native_name"`
	NativeAddress     []string      `json:"native_address"`
	NativeCountry     string        `json:"native_country"`
	Features          []CompanyFlag `json:"features"`
}

// Master is one ledger / group / stock item / unit / cost centre record etc.
// (anything under Gateway > Masters in Tally).
type Master struct {
	RecordID       uint32   `json:"record_id"`
	ObjTypeName    string   `json:"obj_type_name"` // e.g. "LEDGER", "GROUP", "STKITEM"
	Name           string   `json:"name"`
	ParentID       *uint32  `json:"parent_id"`
	ParentName     string   `json:"parent_name"`
	OpeningBalance *float64 `json:"opening_balance"`
	EffectiveDate  string   `json:"effective_date"`
	GUID           string   `json:"guid"`
	IsInternal     bool     `json:"is_internal"`
}

// VoucherLine is one ledger entry (debit or credit) of a voucher.
type VoucherLine struct {
	LedgerID        uint32   `json:"ledger_id"`
	LedgerName      string   `json:"ledger_name"`
	Amount          *float64 `json:"amount"` // positive = debit, negative = credit
	IsParty         bool     `json:"is_party"`
	TaxClass        string   `json:"tax_class"`
	TaxRatePct      *float64 `json:"tax_rate_pct"`
	AssessableValue *float64 `json:"assessable_value"`
	BillAllocations string   `json:"bill_allocations"` // e.g. "INV-1: 1,000.00; INV-2: 500.00"
	CostCentres     string   `json:"cost_centres"`
	Recovered       bool     `json:"recovered"` // true if raw-scanned (no 0x2713 block found)
}

// BillLine is one bill / reference allocation under a ledger line.
type BillLine struct {
	LedgerName   string   `json:"ledger_name"`
	Reference    string   `json:"reference"`
	RefID        *uint32  `json:"ref_id"`
	BillType     *uint32  `json:"bill_type"`
	Amount       *float64 `json:"amount"`
	Date         string   `json:"date"`
	CreditPeriod string   `json:"credit_period"`
}

// BankLine is one bank allocation (cheque / transfer) under a ledger line.
type BankLine struct {
	LedgerName      string   `json:"ledger_name"`
	AllocID         *uint32  `json:"alloc_id"`
	TransactionType string   `json:"transaction_type"`
	InstrumentNo    string   `json:"instrument_no"`
	InstrumentDate  string   `json:"instrument_date"`
	ReconciledDate  string   `json:"reconciled_date"`
	UniqueRef       string   `json:"unique_ref"`
	Amount          *float64 `json:"amount"`
}

// CostLine is one cost-category / cost-centre allocation.
type CostLine struct {
	Source       string   `json:"source"` // "Ledger" or "Inventory"
	LedgerName   string   `json:"ledger_name"`
	CostCentreID uint32   `json:"cost_centre_id"`
	CostCentre   string   `json:"cost_centre"`
	Category     string   `json:"category"`
	Amount       *float64 `json:"amount"`
}

// InventoryLine is one stock-item line (per batch / godown allocation).
type InventoryLine struct {
	LedgerName    string   `json:"ledger_name"`
	EntryIndex    int      `json:"entry_index"`
	ItemID        uint32   `json:"item_id"`
	ItemName      string   `json:"item_name"`
	GodownName    string   `json:"godown_name"`
	ActualQty     *float64 `json:"actual_qty"`
	BilledQty     *float64 `json:"billed_qty"`
	UnitName      string   `json:"unit_name"`
	Rate          *float64 `json:"rate"`
	Amount        *float64 `json:"amount"`
	Batch         string   `json:"batch"`
	DestGodown    string   `json:"dest_godown"`
	OrderNo       string   `json:"order_no"`
	ExplicitBatch bool     `json:"explicit_batch"`
	Direction     string   `json:"direction"` // "In" or "Out"
}

// Voucher is one accounting / inventory / order / payroll voucher, with all
// of its ledger, stock, bill, bank and cost-centre lines.
type Voucher struct {
	RecordID        uint32          `json:"record_id"`
	Date            string          `json:"date"` // "YYYY-MM-DD"
	VoucherTypeName string          `json:"voucher_type_name"`
	VoucherNumber   string          `json:"voucher_number"`
	ReferenceNumber string          `json:"reference_number"`
	PartyName       string          `json:"party_name"`
	Narration       string          `json:"narration"`
	GUID            string          `json:"guid"`
	TotalAmount     *float64        `json:"total_amount"`
	DebitTotal      float64         `json:"debit_total"`
	CreditTotal     float64         `json:"credit_total"`
	Lines           []VoucherLine   `json:"lines"`
	Inventory       []InventoryLine `json:"inventory"`
	Bills           []BillLine      `json:"bills"`
	Banks           []BankLine      `json:"banks"`
	Costs           []CostLine      `json:"costs"`
	IsStub          bool            `json:"is_stub"`
	IsDeleted       bool            `json:"is_deleted"`
}

// FileInfo is one TSDF data file's own health (magic number, page/record
// counts) as found on disk.
type FileInfo struct {
	Name            string `json:"name"`
	Path            string `json:"path"`
	Size            uint64 `json:"size"`
	Magic           uint32 `json:"magic"`
	BlockCount      uint32 `json:"block_count"`
	RecordCount     uint32 `json:"record_count"`
	PageSize        int    `json:"page_size"`
	IsValidTSDF     bool   `json:"is_valid_tsdf"`
	PageCountActual int64  `json:"page_count_actual"`
}

// Dataset is everything Open decodes from one company folder in a single call.
type Dataset struct {
	FolderPath string     `json:"folder_path"`
	FolderName string     `json:"folder_name"`
	Company    Company    `json:"company"`
	Files      []FileInfo `json:"files"`
	Masters    []Master   `json:"masters"`
	Vouchers   []Voucher  `json:"vouchers"`
}

// KindCount is a voucher-kind name with how many vouchers of that kind exist.
type KindCount struct {
	Key   string `json:"key"` // "accounting" | "inventory" | "order" | "payroll"
	Label string `json:"label"`
	Count int    `json:"count"`
}

// ExportedFile describes one Excel file ExportVouchersExcel wrote.
type ExportedFile struct {
	Path  string `json:"path"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// VoucherKind values accepted by ExportVouchersExcel.
const (
	KindAccounting = "accounting"
	KindInventory  = "inventory"
	KindOrder      = "order"
	KindPayroll    = "payroll"
)
