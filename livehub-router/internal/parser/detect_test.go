package parser

import (
	"strings"
	"testing"
)

func TestExtractShareURL(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "xiaohongshu share text",
			input: "89 复制打开小红书，看看【 LiveHub 的作品】 https://xhslink.com/a/AbCdEf ，复制本条信息",
			want:  "https://xhslink.com/a/AbCdEf",
		},
		{
			name:  "douyin share text with punctuation",
			input: "7.43 复制打开抖音，看看【作者的作品】https://v.douyin.com/iAbCdEf/。",
			want:  "https://v.douyin.com/iAbCdEf/",
		},
		{
			name:  "url with query string",
			input: "看看这个 https://www.xiaohongshu.com/explore/123?xsec_token=abc&xsec_source=pc_share 好用",
			want:  "https://www.xiaohongshu.com/explore/123?xsec_token=abc&xsec_source=pc_share",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ExtractShareURL(test.input)
			if err != nil {
				t.Fatalf("ExtractShareURL() error = %v", err)
			}
			if got != test.want {
				t.Errorf("ExtractShareURL() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestExtractShareURLRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{"", "no link here", "ftp://example.com/file"} {
		if _, err := ExtractShareURL(input); err == nil {
			t.Errorf("ExtractShareURL(%q) should fail", input)
		}
	}
}

func TestDetectPlatform(t *testing.T) {
	xhs, err := NewXHS(XHSOptions{BaseURL: "http://xhs:7776", Path: "/getXhsPicUrl"})
	if err != nil {
		t.Fatal(err)
	}
	douyin, err := NewDouyin(DouyinOptions{BaseURL: "http://douyin:80"})
	if err != nil {
		t.Fatal(err)
	}
	parsers := []Parser{xhs, douyin}

	tests := []struct {
		link string
		want string
	}{
		{"https://xhslink.com/a/abc", "xiaohongshu"},
		{"https://www.xiaohongshu.com/explore/123", "xiaohongshu"},
		{"https://v.douyin.com/abc/", "douyin"},
		{"https://www.iesdouyin.com/share/video/123", "douyin"},
	}

	for _, test := range tests {
		selected, err := Detect(test.link, parsers)
		if err != nil {
			t.Fatalf("Detect(%q) error = %v", test.link, err)
		}
		if selected.Platform() != test.want {
			t.Errorf("Detect(%q) = %q, want %q", test.link, selected.Platform(), test.want)
		}
	}
}

func TestDetectUnsupportedPlatform(t *testing.T) {
	xhs, _ := NewXHS(XHSOptions{BaseURL: "http://xhs:7776"})
	if _, err := Detect("https://example.com/video/1", []Parser{xhs}); err == nil {
		t.Fatal("Detect() should reject an unknown platform")
	} else if !strings.Contains(err.Error(), "unsupported platform") {
		t.Errorf("error = %q", err)
	}
}

func TestHostMatchingIsCaseInsensitive(t *testing.T) {
	xhs, _ := NewXHS(XHSOptions{BaseURL: "http://xhs:7776"})
	for _, link := range []string{"https://XHSLink.COM/a/b", "https://www.xiaohongshu.com./explore/1"} {
		selected, err := Detect(link, []Parser{xhs})
		if err != nil {
			t.Fatalf("Detect(%q) error = %v", link, err)
		}
		if selected.Platform() != "xiaohongshu" {
			t.Errorf("Detect(%q) platform = %q", link, selected.Platform())
		}
	}
}
