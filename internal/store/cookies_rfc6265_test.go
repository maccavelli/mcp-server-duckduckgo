package store

import (
	"net/http"
	"net/url"
	"testing"
)

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func cookieNames(cookies []*http.Cookie) map[string]bool {
	names := make(map[string]bool, len(cookies))
	for _, c := range cookies {
		names[c.Name] = true
	}
	return names
}

// A response from one host must not be able to plant a cookie for an
// unrelated host (RFC 6265 §5.3 domain-match).
func TestJarRejectsForeignDomain(t *testing.T) {
	db := setupTestDB(t)
	jar := NewBuntDBJar(db)

	evil := mustURL(t, "https://evil.example/")
	jar.SetCookies(evil, []*http.Cookie{{
		Name:   "planted",
		Value:  "x",
		Domain: "duckduckgo.com",
		Path:   "/",
	}})

	ddg := mustURL(t, "https://duckduckgo.com/")
	if names := cookieNames(jar.Cookies(ddg)); names["planted"] {
		t.Fatal("evil.example planted a duckduckgo.com cookie")
	}
}

// A parent-domain cookie is legitimate only when the request host is
// inside that domain.
func TestJarAcceptsParentDomain(t *testing.T) {
	db := setupTestDB(t)
	jar := NewBuntDBJar(db)

	sub := mustURL(t, "https://html.duckduckgo.com/")
	jar.SetCookies(sub, []*http.Cookie{{
		Name:   "parent",
		Value:  "x",
		Domain: ".duckduckgo.com",
		Path:   "/",
	}})

	for _, raw := range []string{"https://duckduckgo.com/", "https://html.duckduckgo.com/", "https://news.duckduckgo.com/"} {
		if names := cookieNames(jar.Cookies(mustURL(t, raw))); !names["parent"] {
			t.Fatalf("parent-domain cookie missing for %s", raw)
		}
	}
	if names := cookieNames(jar.Cookies(mustURL(t, "https://notduckduckgo.com/"))); names["parent"] {
		t.Fatal("suffix trick: notduckduckgo.com received the cookie")
	}
}

// Public-suffix attributes must be refused (golang.org/x/net/publicsuffix,
// MADR 0013 Amendment 2026-11-29).
func TestJarRejectsPublicSuffixDomain(t *testing.T) {
	db := setupTestDB(t)
	jar := NewBuntDBJar(db)

	for _, domain := range []string{"com", "co.uk", "org"} {
		jar.SetCookies(mustURL(t, "https://example."+domain+"/"), []*http.Cookie{{
			Name:   "psl_" + domain,
			Value:  "x",
			Domain: domain,
			Path:   "/",
		}})
	}
	if names := cookieNames(jar.Cookies(mustURL(t, "https://other.com/"))); names["psl_com"] {
		t.Fatal("Domain=com cookie was stored and served")
	}
	if names := cookieNames(jar.Cookies(mustURL(t, "https://other.co.uk/"))); names["psl_co.uk"] {
		t.Fatal("Domain=co.uk cookie was stored and served")
	}
}

// RFC 6265 §5.1.4 path-match: /fo must not match /foo.
func TestJarPathBoundary(t *testing.T) {
	db := setupTestDB(t)
	jar := NewBuntDBJar(db)

	base := mustURL(t, "https://example.com/foo")
	jar.SetCookies(base, []*http.Cookie{
		{Name: "short", Value: "x", Path: "/fo"},
		{Name: "exact", Value: "x", Path: "/foo"},
	})

	if names := cookieNames(jar.Cookies(mustURL(t, "https://example.com/foo"))); names["short"] {
		t.Fatal("/fo matched /foo; prefix match is not path-match")
	}
	if names := cookieNames(jar.Cookies(mustURL(t, "https://example.com/foo/bar"))); names["short"] {
		t.Fatal("/fo matched /foo/bar")
	}
	for _, raw := range []string{"https://example.com/foo", "https://example.com/foo/bar"} {
		if names := cookieNames(jar.Cookies(mustURL(t, raw))); !names["exact"] {
			t.Fatalf("exact path cookie missing for %s", raw)
		}
	}
	if names := cookieNames(jar.Cookies(mustURL(t, "https://example.com/foobar"))); names["exact"] {
		t.Fatal("/foo matched /foobar")
	}
}

// A cookie whose Path ends in / matches the directory prefix.
func TestJarPathTrailingSlash(t *testing.T) {
	db := setupTestDB(t)
	jar := NewBuntDBJar(db)
	jar.SetCookies(mustURL(t, "https://example.com/dir/"), []*http.Cookie{
		{Name: "dir", Value: "x", Path: "/dir/"},
	})
	if names := cookieNames(jar.Cookies(mustURL(t, "https://example.com/dir/page"))); !names["dir"] {
		t.Fatal("/dir/ did not match /dir/page")
	}
}

// Host-only cookies (no Domain attribute) stay scoped to the exact host.
func TestJarHostOnlyStaysScoped(t *testing.T) {
	db := setupTestDB(t)
	jar := NewBuntDBJar(db)
	jar.SetCookies(mustURL(t, "https://html.duckduckgo.com/"), []*http.Cookie{
		{Name: "hostonly", Value: "x", Path: "/"},
	})
	if names := cookieNames(jar.Cookies(mustURL(t, "https://html.duckduckgo.com/"))); !names["hostonly"] {
		t.Fatal("host-only cookie missing on its own host")
	}
	if names := cookieNames(jar.Cookies(mustURL(t, "https://duckduckgo.com/"))); names["hostonly"] {
		t.Fatal("host-only cookie leaked to the parent domain")
	}
}
