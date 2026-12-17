package manualasset

import (
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// accountPageHTML builds a stand-in for the manual account page.
//
// Shaped after the real one, including the parts that made naive parsing fail:
// several forms before the one that matters, each with its own
// authenticity_token, and an unrelated error block that is present on every
// render.
func accountPageHTML(rows string) string {
	return `<html><head><meta name="csrf-token" content="PAGE-TOKEN"></head><body>
<div class="alert alert-error">振替元と振替先のどちらかは必ず選択してください。</div>

<form id="js-form-change-group" action="/groups/change_group" method="post">
  <input type="hidden" name="authenticity_token" value="WRONG-TOKEN-1" />
</form>

<form class="form-horizontal" id="new_user_asset_det" action="/bs/portfolio/new" method="post">
  <input type="hidden" name="authenticity_token" value="CREATE-TOKEN" />
  <input type="hidden" name="user_asset_det[id]" id="user_asset_det_id" />
  <select required="required" name="user_asset_det[sub_account_id_hash]">
    <option selected="selected" value="SUBACC-HASH">PayPay証券</option>
    <option value="0">なし</option>
  </select>
  <select required="required" name="user_asset_det[asset_subclass_id]">
    <option value="15">米国株</option>
  </select>
  <input required="required" type="text" name="user_asset_det[name]" />
  <input required="required" value="" type="text" name="user_asset_det[value]" />
  <input value="" type="text" name="user_asset_det[entried_price]" />
  <input value="" type="text" name="user_asset_det[entried_at]" />
  <input type="submit" name="commit" value="この内容で登録する" />
</form>
` + rows + `

<form id="rollover_form" action="/accounts/rollover" method="post">
  <input type="hidden" name="authenticity_token" value="WRONG-TOKEN-2" />
</form>
</body></html>`
}

// entryRowHTML builds one existing holding's edit form, as the page renders it.
//
// The name is HTML-escaped, because any real page must escape an attribute
// value. A fake that did not let "AT&T" survive a round trip it cannot survive
// on the live site, and the duplicate-row bug that caused was invisible here.
func entryRowHTML(hash, id, name, value, acquisition, subclass, token string) string {
	name = html.EscapeString(name)
	return `
<form class="form-horizontal" id="new_user_asset_det_` + hash + `" action="/bs/portfolio/edit" method="post">
  <input type="hidden" name="authenticity_token" value="` + token + `" />
  <input type="hidden" name="_method" value="put" />
  <input value="` + id + `" type="hidden" name="user_asset_det[id]" />
  <input value="SUBACC-HASH" type="hidden" name="user_asset_det[sub_account_id_hash]" />
  <input value="` + subclass + `" type="hidden" name="user_asset_det[asset_subclass_id]" />
  <input required="required" value="` + name + `" type="text" name="user_asset_det[name]" />
  <input required="required" value="` + value + `" type="text" name="user_asset_det[value]" />
  <input value="` + acquisition + `" type="text" name="user_asset_det[entried_price]" />
  <input value="" type="text" name="user_asset_det[entried_at]" />
  <input type="submit" name="commit" value="この内容で登録する" />
</form>`
}

// accountServing is an Account whose every request is answered with body.
//
// The code under test builds absolute https://moneyforward.com URLs, and the
// in-memory network takes them as written: the client sends every request to
// this handler whatever host it names, so nothing has to rewrite the URL and the
// path the handler sees is the path the code asked for.
func accountServing(t *testing.T, body string) Account {
	t.Helper()
	srv := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	return Account{HTTP: srv.Client(), AssetID: "ASSET-HASH"}
}

func TestAccountEntries(t *testing.T) {
	page := accountPageHTML(
		entryRowHTML("HASH-A", "1001", "[米国株] テスト電機", "456789", "400000", "15", "TOKEN-A") +
			entryRowHTML("HASH-B", "1002", "[投信ミ] テストAIファンド", "5432", "", "12", "TOKEN-B"),
	)

	entries, err := accountServing(t, page).Entries(t.Context())
	if err != nil {
		t.Fatalf("Entries() error = %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("Entries() returned %d entries, want 2", len(entries))
	}

	a := entries[0]
	if a.Name != "[米国株] テスト電機" || a.Yen != 456789 {
		t.Errorf("first entry = %q %d", a.Name, a.Yen)
	}
	// Both identifiers, because an update needs one and a delete the other.
	if a.ID != "1001" {
		t.Errorf("ID = %q, want the numeric id an update addresses", a.ID)
	}
	if a.Hash != "HASH-A" {
		t.Errorf("Hash = %q, want the hash a delete addresses", a.Hash)
	}
	// The row's own token, not the create form's.
	if a.Token != "TOKEN-A" {
		t.Errorf("Token = %q, want this row's edit-form token", a.Token)
	}
	if !a.HasAcquisition || a.AcquisitionYen != 400000 {
		t.Errorf("acquisition = %d (known=%v), want 400000", a.AcquisitionYen, a.HasAcquisition)
	}
	if a.Subclass != subclassUSStock {
		t.Errorf("Subclass = %d, want %d", a.Subclass, subclassUSStock)
	}

	// A blank acquisition is "not recorded", not zero: MoneyForward would then
	// take the cost to equal the value and report no profit at all.
	b := entries[1]
	if b.HasAcquisition {
		t.Errorf("second entry reports a known acquisition of %d, want none", b.AcquisitionYen)
	}
}

func TestAccountEntriesOnEmptyAccount(t *testing.T) {
	entries, err := accountServing(t, accountPageHTML("")).Entries(t.Context())
	if err != nil {
		t.Fatalf("Entries() error = %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("Entries() returned %d entries for an empty account", len(entries))
	}
}

func TestAccountURL(t *testing.T) {
	got := Account{AssetID: "ABC"}.URL()
	if !strings.HasSuffix(got, "/accounts/show_manual/ABC") {
		t.Errorf("URL() = %q", got)
	}
}
