//go:build integration

package parser

import (
	"context"
	"net/url"
	"os"
	"testing"
	"time"
)

// Opt-in checks against the real <DOMAIN> upstreams. Normal `go test ./...`
// does not compile this file (build tag "integration").
//
//	LIVEHUB_TEST_XHS_URL=http://<NAS_IP>:7776 \
//	LIVEHUB_TEST_XHS_LINK=https://xhslink.com/xxxxx \
//	LIVEHUB_TEST_DTK_URL=http://<NAS_IP>:10088 \
//	LIVEHUB_TEST_DTK_KEY=dtk_xxx \
//	LIVEHUB_TEST_DOUYIN_LINK=https://v.douyin.com/xxxxx/ \
//	go test -tags=integration ./internal/parser -run TestLiveUpstreams -v
func TestLiveUpstreams(t *testing.T) {
	xhsURL := os.Getenv("LIVEHUB_TEST_XHS_URL")
	xhsLink := os.Getenv("LIVEHUB_TEST_XHS_LINK")
	dtkURL := os.Getenv("LIVEHUB_TEST_DTK_URL")
	dtkKey := os.Getenv("LIVEHUB_TEST_DTK_KEY")
	douyinLink := os.Getenv("LIVEHUB_TEST_DOUYIN_LINK")

	if xhsURL == "" && dtkURL == "" {
		t.Skip("set LIVEHUB_TEST_XHS_URL / LIVEHUB_TEST_DTK_URL to run live checks")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	if xhsURL != "" {
		if xhsLink == "" {
			t.Fatal("LIVEHUB_TEST_XHS_LINK is required with LIVEHUB_TEST_XHS_URL")
		}
		XHS, err := NewXHS(XHSOptions{BaseURL: xhsURL, Path: "/getXhsPicUrl"})
		if err != nil {
			t.Fatal(err)
		}
		result, err := XHS.Parse(ctx, xhsLink)
		if err != nil {
			t.Fatalf("live xhs parse: %v", err)
		}
		if len(result.Items) == 0 {
			t.Fatal("live xhs returned no items")
		}
		for _, item := range result.Items {
			for _, raw := range []string{item.ImageURL, item.VideoURL} {
				if raw == "" {
					continue
				}
				parsed, err := url.Parse(raw)
				if err != nil || parsed.Scheme != "https" {
					t.Errorf("xhs item URL is not https: %q", raw)
				}
			}
			if item.Type == "live_photo" && (item.ImageURL == "" || item.VideoURL == "") {
				t.Errorf("incomplete live photo item: %#v", item)
			}
		}
		t.Logf("live xhs: %d items, first type=%s", len(result.Items), result.Items[0].Type)
	}

	if dtkURL != "" {
		if dtkKey == "" {
			t.Fatal("LIVEHUB_TEST_DTK_KEY is required with LIVEHUB_TEST_DTK_URL")
		}
		if douyinLink == "" {
			douyinLink = "https://v.douyin.com/xxxxx/"
		}
		Douyin, err := NewDouyin(DouyinOptions{
			BaseURL:     dtkURL,
			APIKey:      dtkKey,
			WaitSeconds: 20,
			IncludeRaw:  true,
			Path:        "/api/v1/douyin/video",
		})
		if err != nil {
			t.Fatal(err)
		}
		result, err := Douyin.Parse(ctx, douyinLink)
		if err != nil {
			t.Fatalf("live dtk parse: %v", err)
		}
		if result.Title == "" || len(result.Items) == 0 {
			t.Fatalf("live dtk returned incomplete result: %#v", result)
		}
		for _, item := range result.Items {
			for _, raw := range []string{item.ImageURL, item.VideoURL} {
				if raw == "" {
					continue
				}
				parsed, err := url.Parse(raw)
				if err != nil || parsed.Scheme != "https" {
					t.Errorf("douyin item URL is not https: %q", raw)
				}
			}
		}
		t.Logf("live dtk: title=%q items=%d first type=%s", result.Title, len(result.Items), result.Items[0].Type)
	}
}
