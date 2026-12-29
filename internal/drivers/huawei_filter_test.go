package drivers

import (
	"reflect"
	"testing"
)

func TestGetMacToken(t *testing.T) {
	html := `<input type="hidden" id="hwonttoken" value="abc123">`
	if got := getMacToken(html); got != "abc123" {
		t.Fatalf("getMacToken = %q, want abc123", got)
	}
	if got := getMacToken("<html></html>"); got != "" {
		t.Fatalf("getMacToken missing = %q, want empty", got)
	}
}

func TestFilterDomainsLAN(t *testing.T) {
	html := `new stMicFilter("Domain1","aa:bb","x");new stMacFilter("Domain2","cc:dd","y");new stMacFilter("", "", "")`
	got := filterDomains(html, lanFilterRE)
	want := []string{"Domain1", "Domain2"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("filterDomains = %v, want %v", got, want)
	}
}

func TestFilterDomainsWLAN(t *testing.T) {
	html := `new stMacFilter("WlanDomain1","aa:bb","cc:dd","other")`
	got := filterDomains(html, wlanFilterRE)
	want := []string{"WlanDomain1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("filterDomains = %v, want %v", got, want)
	}
}
