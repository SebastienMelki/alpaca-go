package marketdata

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	marketdatav1beta "github.com/sebastienmelki/alpaca-go/internal/gen/alpaca/marketdata/v1beta"
)

// corporateActionsResponse mirrors Alpaca's /v1/corporate-actions response for
// the 15 Dec 2026 renames (ARKB→TBIT, FULC→SLTE with a 30:1 reverse split) and
// FULC's dividends, with every field the docs define. The client rejects
// unknown fields by default, so a field missing from the proto fails the test.
const corporateActionsResponse = `{
  "corporate_actions": {
    "name_changes": [
      {"id": "9f1c3f6e-6c1b-4b55-9a1e-1d6a0f3f6a01", "old_symbol": "ARKB", "old_cusip": "040919102", "old_isin": "US0409191023",
       "new_symbol": "TBIT", "new_cusip": "040919102", "new_isin": "US0409191023", "currency": "USD", "process_date": "2026-12-15"},
      {"id": "9f1c3f6e-6c1b-4b55-9a1e-1d6a0f3f6a02", "old_symbol": "FULC", "old_cusip": "359616109", "old_isin": "US3596161097",
       "new_symbol": "SLTE", "new_cusip": "83104H103", "new_isin": "US83104H1032", "currency": "USD", "process_date": "2026-12-15"}
    ],
    "reverse_splits": [
      {"id": "9f1c3f6e-6c1b-4b55-9a1e-1d6a0f3f6a03", "symbol": "FULC", "new_symbol": "SLTE",
       "old_cusip": "359616109", "new_cusip": "83104H103", "old_isin": "US3596161097", "new_isin": "US83104H1032",
       "old_rate": 30, "new_rate": 1, "currency": "USD",
       "process_date": "2026-12-15", "ex_date": "2026-12-15", "record_date": "2026-12-15", "payable_date": "2026-12-15"}
    ],
    "cash_dividends": [
      {"id": "9f1c3f6e-6c1b-4b55-9a1e-1d6a0f3f6a04", "symbol": "FULC", "cusip": "359616109", "isin": "US3596161097",
       "rate": 3.6082, "special": false, "foreign": false, "currency": "USD",
       "process_date": "2026-12-10", "ex_date": "2026-12-10", "record_date": "2026-12-10", "payable_date": "2026-12-10"},
      {"id": "9f1c3f6e-6c1b-4b55-9a1e-1d6a0f3f6a05", "symbol": "FULC", "cusip": "359616109", "isin": "US3596161097",
       "rate": 3.6082, "special": true, "foreign": false, "sub_type": "return_of_capital", "currency": "USD",
       "process_date": "2026-12-10", "ex_date": "2026-12-15", "record_date": "2026-12-08", "payable_date": "2026-12-12",
       "due_bill_on_date": "2026-12-07", "due_bill_off_date": "2026-12-15"}
    ],
    "forward_splits": [
      {"id": "9f1c3f6e-6c1b-4b55-9a1e-1d6a0f3f6a06", "symbol": "SRE", "cusip": "816851109", "isin": "US8168511090",
       "old_rate": 1, "new_rate": 2, "currency": "USD", "process_date": "2023-08-22", "ex_date": "2023-08-22",
       "record_date": "2023-08-14", "payable_date": "2023-08-21", "due_bill_redemption_date": "2023-08-23"}
    ],
    "stock_dividends": [
      {"id": "9f1c3f6e-6c1b-4b55-9a1e-1d6a0f3f6a07", "symbol": "MSBC", "cusip": "605015106", "isin": "US6050151063",
       "rate": 1.05, "additional_rate": 0.05, "currency": "USD", "process_date": "2023-05-19", "ex_date": "2023-05-19",
       "record_date": "2023-05-22", "payable_date": "2023-05-05"}
    ],
    "spin_offs": [
      {"id": "9f1c3f6e-6c1b-4b55-9a1e-1d6a0f3f6a08", "source_symbol": "JUPW", "source_cusip": "48208F105", "source_isin": "US48208F1057",
       "source_rate": 19.35, "new_symbol": "SRM", "new_cusip": "85237B101", "new_isin": "US85237B1017", "new_rate": 1,
       "currency": "USD", "process_date": "2023-08-15", "ex_date": "2023-08-15", "record_date": "2023-08-15"}
    ],
    "partial_calls": [
      {"id": "9f1c3f6e-6c1b-4b55-9a1e-1d6a0f3f6a09", "symbol": "XYZP", "cusip": "000000001", "isin": "US0000000011",
       "price": 25, "dividend_rate": 0.12, "lottery_type": "original", "lottery_date": "2026-11-20",
       "results_publication_date": "2026-11-21", "currency": "USD", "process_date": "2026-12-01",
       "record_date": "2026-11-25", "payable_date": "2026-12-01"}
    ],
    "reorganizations": [
      {"id": "9f1c3f6e-6c1b-4b55-9a1e-1d6a0f3f6a10", "symbol": "ABCD", "cusip": "000000002", "isin": "US0000000029",
       "cash_rate": 1.5, "currency": "USD", "process_date": "2026-12-02", "effective_date": "2026-12-02", "payable_date": "2026-12-03",
       "stock_movements": [{"symbol": "ABCE", "cusip": "000000003", "isin": "US0000000037", "source_rate": 1, "new_rate": 0.5}]}
    ],
    "capital_gains_distributions": [
      {"id": "9f1c3f6e-6c1b-4b55-9a1e-1d6a0f3f6a11", "symbol": "VTI", "cusip": "922908769", "isin": "US9229087690",
       "long_term_rate": 0.21, "short_term_rate": 0.04, "currency": "USD", "process_date": "2026-12-12",
       "ex_date": "2026-12-12", "record_date": "2026-12-12", "payable_date": "2026-12-16"}
    ]
  },
  "next_page_token": "Y3Vyc29yMg=="
}`

func TestGetCorporateActionsDecodesAllFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/corporate-actions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		q := r.URL.Query()
		if got := q.Get("region"); got != "us" {
			t.Errorf("region = %q, want us", got)
		}
		if got := q.Get("data_quality"); got != "all" {
			t.Errorf("data_quality = %q, want all", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(corporateActionsResponse))
	}))
	defer server.Close()

	// Default client: unknown fields are rejected.
	client := NewClient("test-key", "test-secret", WithBaseURL(server.URL))
	resp, err := client.V1Beta.GetCorporateActions(context.Background(), &marketdatav1beta.GetCorporateActionsRequest{
		Symbols:     "FULC,SLTE,ARKB,TBIT",
		Start:       "2026-12-10",
		End:         "2026-12-17",
		Region:      "us",
		DataQuality: "all",
	})
	if err != nil {
		t.Fatalf("GetCorporateActions: %v", err)
	}
	if resp.GetNextPageToken() != "Y3Vyc29yMg==" {
		t.Errorf("next_page_token = %q", resp.GetNextPageToken())
	}
	ca := resp.GetCorporateActions()

	rs := ca.GetReverseSplits()
	if len(rs) != 1 || rs[0].GetSymbol() != "FULC" || rs[0].GetNewSymbol() != "SLTE" ||
		rs[0].GetOldRate() != 30 || rs[0].GetNewRate() != 1 ||
		rs[0].GetNewIsin() != "US83104H1032" || rs[0].GetOldIsin() != "US3596161097" || rs[0].GetCurrency() != "USD" {
		t.Errorf("reverse_splits = %v", rs)
	}

	nc := ca.GetNameChanges()
	if len(nc) != 2 || nc[0].GetOldSymbol() != "ARKB" || nc[0].GetNewSymbol() != "TBIT" ||
		nc[1].GetNewCusip() != "83104H103" || nc[1].GetNewIsin() != "US83104H1032" || nc[1].GetCurrency() != "USD" {
		t.Errorf("name_changes = %v", nc)
	}

	cd := ca.GetCashDividends()
	if len(cd) != 2 || !cd[1].GetSpecial() || cd[1].GetExDate() != "2026-12-15" || cd[1].GetProcessDate() != "2026-12-10" ||
		cd[1].GetSubType() != "return_of_capital" || cd[1].GetIsin() != "US3596161097" {
		t.Errorf("cash_dividends = %v", cd)
	}

	if fs := ca.GetForwardSplits(); len(fs) != 1 || fs[0].GetIsin() != "US8168511090" || fs[0].GetCurrency() != "USD" {
		t.Errorf("forward_splits = %v", fs)
	}
	if sd := ca.GetStockDividends(); len(sd) != 1 || sd[0].GetAdditionalRate() != 0.05 || sd[0].GetRate() != 1.05 {
		t.Errorf("stock_dividends = %v", sd)
	}
	if so := ca.GetSpinOffs(); len(so) != 1 || so[0].GetSourceIsin() != "US48208F1057" || so[0].GetNewIsin() != "US85237B1017" {
		t.Errorf("spin_offs = %v", so)
	}
	if pc := ca.GetPartialCalls(); len(pc) != 1 || pc[0].GetPrice() != 25 || pc[0].GetLotteryType() != "original" {
		t.Errorf("partial_calls = %v", pc)
	}
	if ro := ca.GetReorganizations(); len(ro) != 1 || len(ro[0].GetStockMovements()) != 1 ||
		ro[0].GetStockMovements()[0].GetNewRate() != 0.5 {
		t.Errorf("reorganizations = %v", ro)
	}
	if cg := ca.GetCapitalGainsDistributions(); len(cg) != 1 || cg[0].GetLongTermRate() != 0.21 || cg[0].GetShortTermRate() != 0.04 {
		t.Errorf("capital_gains_distributions = %v", cg)
	}
}
