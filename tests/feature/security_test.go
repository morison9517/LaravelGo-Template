package feature_test

import (
	"regexp"
	"strings"
	"testing"

	"app/tests"
)

var cspNonce = regexp.MustCompile(`'nonce-([A-Za-z0-9]+)'`)

func TestPagesOnlyRunScriptsThatCarryTheRequestNonce(t *testing.T) {
	client := tests.New(t)

	first := client.Get("/login").AssertOK().
		AssertHeaderContains("Content-Security-Policy", "'strict-dynamic'").
		AssertHeaderContains("Content-Security-Policy", "object-src 'none'")

	match := cspNonce.FindStringSubmatch(first.Header.Get("Content-Security-Policy"))
	if match == nil {
		t.Fatalf("Content-Security-Policy has no nonce: %q", first.Header.Get("Content-Security-Policy"))
	}

	for _, tag := range regexp.MustCompile(`<script[^>]*>`).FindAllString(first.Body, -1) {
		if strings.Contains(tag, `type="application/json"`) {
			continue // Inertia のページデータ。実行されないので nonce は要らない
		}
		if !strings.Contains(tag, `nonce="`+match[1]+`"`) {
			t.Errorf("script tag without the request nonce: %s", tag)
		}
	}

	second := client.Get("/login").AssertOK()
	if strings.Contains(second.Header.Get("Content-Security-Policy"), match[1]) {
		t.Error("the nonce must change with every request")
	}
}
