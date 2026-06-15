package imdb

import (
	"testing"

	"github.com/tamnd/any-cli/kit"
)

// These tests are offline: they check the URI driver's pure string functions
// and the kit registration. Network behaviour is covered in imdb_test.go.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "imdb" {
		t.Errorf("Scheme = %q, want imdb", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "imdb" {
		t.Errorf("Identity.Binary = %q, want imdb", info.Identity.Binary)
	}
}

func TestClassifyTitle(t *testing.T) {
	cases := []struct {
		in      string
		wantTyp string
		wantID  string
	}{
		{"tt1375666", "title", "tt1375666"},
		{"tt0111161", "title", "tt0111161"},
		{"https://www.imdb.com/title/tt0111161/", "title", "tt0111161"},
	}
	for _, tc := range cases {
		typ, id, err := Domain{}.Classify(tc.in)
		if err != nil {
			t.Errorf("Classify(%q) error: %v", tc.in, err)
			continue
		}
		if typ != tc.wantTyp || id != tc.wantID {
			t.Errorf("Classify(%q) = (%q, %q), want (%q, %q)", tc.in, typ, id, tc.wantTyp, tc.wantID)
		}
	}
}

func TestLocateTitle(t *testing.T) {
	got, err := Domain{}.Locate("title", "tt0111161")
	want := "https://" + Host + "/title/tt0111161/"
	if err != nil || got != want {
		t.Errorf("Locate(title, tt0111161) = (%q, %v), want (%q, nil)", got, err, want)
	}
}

func TestRegistration(t *testing.T) {
	// The init() in domain.go registers the domain. kit.Open() must find it.
	h, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}

	d := &TitleDetail{
		ID:   "tt0111161",
		Name: "The Shawshank Redemption",
		URL:  "https://" + Host + "/title/tt0111161/",
	}
	u, err := h.Mint(d)
	if err != nil {
		t.Fatalf("Mint: %v", err)
	}
	want := "imdb://title/tt0111161"
	if u.String() != want {
		t.Errorf("Mint = %q, want %q", u.String(), want)
	}
}
