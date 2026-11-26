package parser

import "testing"

func TestNormalizeMediaURL(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{
			in:   "http://sns-video-v6.xhscdn.com/stream/live.mp4?sign=abc",
			want: "https://sns-video-v6.xhscdn.com/stream/live.mp4?sign=abc",
		},
		{
			in:   "http://p3.douyinpic.com/image.jpg",
			want: "https://p3.douyinpic.com/image.jpg",
		},
		{
			in:   "https://ci.xiaohongshu.com/note",
			want: "https://ci.xiaohongshu.com/note",
		},
		{
			in:   "http://example.com/file.jpg",
			want: "http://example.com/file.jpg",
		},
		{
			in:   "not a url",
			want: "not a url",
		},
	}
	for _, test := range tests {
		if got := normalizeMediaURL(test.in); got != test.want {
			t.Errorf("normalizeMediaURL(%q) = %q, want %q", test.in, got, test.want)
		}
	}
}
