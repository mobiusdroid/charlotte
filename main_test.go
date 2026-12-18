package main

import (
	"encoding/xml"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

const lastModified = "Wed, 21 Oct 2015 07:28:00 GMT"

// sitemap mirrors the XML the tool writes, so tests compare parsed values.
type sitemap struct {
	XMLName xml.Name `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
	URLs    []struct {
		Loc     string `xml:"loc"`
		LastMod string `xml:"lastmod"`
	} `xml:"url"`
}

// TestMain runs the real main instead of the tests when CHARLOTTE_RUN_MAIN is set.
func TestMain(m *testing.M) {
	// main calls os.Exit on errors, which would kill the test run, so those
	// cases re-execute this test binary as the tool.
	if os.Getenv("CHARLOTTE_RUN_MAIN") == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

// runMain calls main in this process, so it counts towards coverage.
//
// address and filename are passed as the -a and -f flags.
func runMain(t *testing.T, address, filename string) {
	t.Helper()
	oldArgs, oldFlags := os.Args, flag.CommandLine
	defer func() { os.Args, flag.CommandLine = oldArgs, oldFlags }()
	os.Args = []string{"charlotte", "-a", address, "-f", filename}
	flag.CommandLine = flag.NewFlagSet("charlotte", flag.PanicOnError)
	main()
}

// runMainExpectingFailure runs the tool as a subprocess and checks it exits 1.
//
// address and filename are passed as the -a and -f flags. It returns stderr.
func runMainExpectingFailure(t *testing.T, address, filename string) string {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-a", address, "-f", filename)
	cmd.Env = append(os.Environ(), "CHARLOTTE_RUN_MAIN=1")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 {
		t.Fatalf("got error %v, want exit status 1; stderr: %s", err, stderr.String())
	}
	return stderr.String()
}

// newSite starts a test site that is closed when the test ends.
//
// pages maps each path to its HTML; other paths return 404. modified is the
// Last-Modified header, left out when empty. It returns the site's base URL.
func newSite(t *testing.T, pages map[string]string, modified string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if modified != "" {
			w.Header().Set("Last-Modified", modified)
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	return server.URL
}

// readSitemap parses filename, failing the test if it isn't a valid sitemap.
func readSitemap(t *testing.T, filename string) sitemap {
	t.Helper()
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var result sitemap
	// Unmarshal ignores anything after the root element, which is exactly
	// where leftovers from an older, longer file would be.
	if !strings.HasSuffix(string(data), "</urlset>") || strings.Count(string(data), "</urlset>") != 1 {
		t.Fatalf("sitemap doesn't end at its only </urlset>:\n%s", data)
	}
	if err := xml.Unmarshal(data, &result); err != nil {
		t.Fatalf("invalid XML: %v\n%s", err, data)
	}
	return result
}

// locs returns the sitemap's URLs in sorted order.
func locs(s sitemap) []string {
	var result []string
	for _, u := range s.URLs {
		result = append(result, u.Loc)
	}
	sort.Strings(result)
	return result
}

// TestConvertLastmod checks the header date becomes YYYY-MM-DD.
func TestConvertLastmod(t *testing.T) {
	if got := convert_lastmod(lastModified); got != "2015-10-21" {
		t.Errorf("got %q, want 2015-10-21", got)
	}
}

// TestConvertLastmodUnparsable checks a bad date falls back to today.
func TestConvertLastmodUnparsable(t *testing.T) {
	before := time.Now().Format("2006-01-02")
	got := convert_lastmod("not a date")
	after := time.Now().Format("2006-01-02")
	if got != before && got != after {
		t.Errorf("got %q, want today (%s)", got, after)
	}
}

// TestConvertURL checks characters that are special in XML are escaped.
func TestConvertURL(t *testing.T) {
	got := convert_url("http://example.com/a?x=1&y=2")
	if want := "http://example.com/a?x=1&amp;y=2"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestCrawl checks linked pages are listed once, and other sites are not.
// The test site has a port in its URL, so this covers those too.
func TestCrawl(t *testing.T) {
	site := newSite(t, map[string]string{
		"/":     `<a href="/a?x=1&amp;y=2">a</a> <a href="http://other.invalid/">other</a> <a href="mailto:a@example.com">mail</a>`,
		"/a":    `<a href="/">home</a> <a href="/deep">deep</a>`,
		"/deep": `<a href="/a?x=1&amp;y=2#part">a again</a>`,
	}, lastModified)
	filename := filepath.Join(t.TempDir(), "sitemap.xml")

	runMain(t, site+"/", filename)

	result := readSitemap(t, filename)
	want := []string{site + "/", site + "/a?x=1&y=2", site + "/deep"}
	if got := locs(result); !reflect.DeepEqual(got, want) {
		t.Errorf("got URLs %q, want %q", got, want)
	}
	for _, u := range result.URLs {
		if u.LastMod != "2015-10-21" {
			t.Errorf("%s: got lastmod %q, want 2015-10-21", u.Loc, u.LastMod)
		}
	}
}

// TestMissingLastModified checks lastmod is left out when the header is absent.
func TestMissingLastModified(t *testing.T) {
	site := newSite(t, map[string]string{"/": "home"}, "")
	filename := filepath.Join(t.TempDir(), "sitemap.xml")

	runMain(t, site+"/", filename)

	if got := locs(readSitemap(t, filename)); !reflect.DeepEqual(got, []string{site + "/"}) {
		t.Errorf("got URLs %q, want only the home page", got)
	}
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "lastmod") {
		t.Errorf("sitemap has a lastmod element:\n%s", data)
	}
}

// TestOverwriteLongerFile checks nothing is left over from a longer old sitemap.
func TestOverwriteLongerFile(t *testing.T) {
	site := newSite(t, map[string]string{"/": "home"}, lastModified)
	filename := filepath.Join(t.TempDir(), "sitemap.xml")
	if err := os.WriteFile(filename, []byte(strings.Repeat("old contents\n", 1000)), 0644); err != nil {
		t.Fatal(err)
	}

	runMain(t, site+"/", filename)

	readSitemap(t, filename)
}

// TestInvalidAddress checks bad addresses fail and leave an existing file alone.
func TestInvalidAddress(t *testing.T) {
	for _, address := range []string{"example.com", "www.example.com:443", "ftp://example.com", "https://"} {
		t.Run(address, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "sitemap.xml")
			if err := os.WriteFile(filename, []byte("old"), 0644); err != nil {
				t.Fatal(err)
			}

			stderr := runMainExpectingFailure(t, address, filename)

			if !strings.Contains(stderr, "must begin with http:// or https://") {
				t.Errorf("unexpected error message: %s", stderr)
			}
			data, err := os.ReadFile(filename)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != "old" {
				t.Errorf("existing file was changed to %q", data)
			}
		})
	}
}

// TestCrawlFailure checks an unreachable site or a missing start page is reported.
func TestCrawlFailure(t *testing.T) {
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	addresses := map[string]string{
		"unreachable": closed.URL,
		"not found":   newSite(t, nil, ""),
	}
	for name, address := range addresses {
		t.Run(name, func(t *testing.T) {
			stderr := runMainExpectingFailure(t, address, filepath.Join(t.TempDir(), "sitemap.xml"))
			if !strings.Contains(stderr, "Could not crawl "+address) {
				t.Errorf("unexpected error message: %s", stderr)
			}
		})
	}
}
