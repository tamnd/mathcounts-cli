package mathcounts

import (
	"testing"
)

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "mathcounts" {
		t.Errorf("Scheme = %q, want mathcounts", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "mathcounts" {
		t.Errorf("Identity.Binary = %q, want mathcounts", info.Identity.Binary)
	}
}

func TestLocate_competition(t *testing.T) {
	got, err := Domain{}.Locate("competition", "resources/past-competition-problems")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://www.mathcounts.org/resources/past-competition-problems"
	if got != want {
		t.Errorf("Locate = %q, want %q", got, want)
	}
}

func TestLocate_unknownType(t *testing.T) {
	_, err := Domain{}.Locate("unknown", "foo")
	if err == nil {
		t.Error("expected error for unknown type")
	}
}
