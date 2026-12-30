package parser

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/p4ccu/LiveHub/livehub-router/internal/model"
)

const xhsPageUserAgent = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) " +
	"AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148"

var (
	// The note author in XHS's mobile page state uses capital-N nickName,
	// while commenters use lowercase nickname. Matching the note user object
	// avoids accidentally taking the first commenter as the author.
	xhsPageAuthorPattern      = regexp.MustCompile(`"user"\s*:\s*\{[^{}]*"nickName"\s*:\s*"(([^"\\]|\\.)*)"`)
	xhsPageAuthorLoosePattern = regexp.MustCompile(`"nickName"\s*:\s*"(([^"\\]|\\.)*)"`)
)

// XHSOptions configures the nfe-w/xhs_pic_download adapter.
type XHSOptions struct {
	BaseURL string
	Path    string
	Cookie  string
	Client  HTTPDoer
	// FetchPageAuthor enables a fallback HTML fetch of the share page when the
	// upstream parser does not include the author field.
	FetchPageAuthor bool
}

// XHS adapts nfe-w/xhs_pic_download (POST /getXhsPicUrl).
type XHS struct {
	endpoint        string
	cookie          string
	client          HTTPDoer
	fetchPageAuthor bool
}

// NewXHS builds the adapter and validates its endpoint.
func NewXHS(opts XHSOptions) (*XHS, error) {
	endpoint, err := joinEndpoint(opts.BaseURL, opts.Path)
	if err != nil {
		return nil, err
	}
	client := opts.Client
	if client == nil {
		client = http.DefaultClient
	}
	return &XHS{
		endpoint:        endpoint,
		cookie:          opts.Cookie,
		client:          client,
		fetchPageAuthor: opts.FetchPageAuthor,
	}, nil
}

// Platform implements Parser.
func (p *XHS) Platform() string { return model.PlatformXiaohongshu }

// Match implements Parser.
func (p *XHS) Match(link *url.URL) bool {
	host := link.Hostname()
	return hostMatches(host, "xiaohongshu.com") ||
		hostMatches(host, "xhslink.com") ||
		hostMatches(host, "xhslink.cn")
}

// xhsStructuredItem is the enhanced items[] entry from xhs_pic_download.
type xhsStructuredItem struct {
	Type              string `json:"type"`
	ImageURL          string `json:"imageUrl"`
	OriginalURL       string `json:"originalUrl"`
	LivePhotoVideoURL string `json:"livePhotoVideoUrl"`
	IsLivePhoto       bool   `json:"isLivePhoto"`
	IsVideoCover      bool   `json:"isVideoCover"`
	IsNoteCover       bool   `json:"isNoteCover"`
	IsRedundantCover  bool   `json:"isRedundantCover"`
	VideoURL          string `json:"videoUrl"`
	VideoFallbackURL  string `json:"videoFallbackUrl"`
	CoverURL          string `json:"coverUrl"`
}

// Parse implements Parser.
func (p *XHS) Parse(ctx context.Context, shareURL string) (*Result, error) {
	endpoint, err := url.Parse(p.endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid xhs endpoint: %w", err)
	}
	// LiveHub owns downloading and PhotoKit import, so disable the parser's
	// own Live Photo worker forwarding to avoid duplicate library entries.
	query := endpoint.Query()
	query.Set("import", "0")
	endpoint.RawQuery = query.Encode()

	payload := map[string]string{"shareText": shareURL}
	if p.cookie != "" {
		payload["xhsCookie"] = p.cookie
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode xhs request: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build xhs request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", defaultUserAgent)

	response, err := p.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("call xhs parser: %w", err)
	}
	responseBody, err := readLimitedBody(response)
	if err != nil {
		return nil, err
	}
	if err := ensureSuccess(response, responseBody); err != nil {
		return nil, err
	}

	var decoded struct {
		PicURLArray []string            `json:"picUrlArray"`
		Items       []xhsStructuredItem `json:"items"`
		Error       string              `json:"error"`
	}
	if err := json.Unmarshal(responseBody, &decoded); err != nil {
		return nil, fmt.Errorf("decode xhs response: %w", err)
	}
	if decoded.Error != "" {
		return nil, fmt.Errorf("xhs parser: %s", decoded.Error)
	}

	var root map[string]any
	decoder := json.NewDecoder(bytes.NewReader(responseBody))
	decoder.UseNumber()
	if err := decoder.Decode(&root); err != nil {
		return nil, fmt.Errorf("decode xhs response: %w", err)
	}

	items := xhsStructuredItems(decoded.Items)
	if len(items) == 0 {
		// Older xhs_pic_download versions only return the flat array.
		items = xhsItems(decoded.PicURLArray)
	}
	if len(items) == 0 {
		return nil, ErrNoMedia
	}

	author := extractAuthor(root)
	if author == "" && p.fetchPageAuthor {
		author = p.fetchAuthorFromPage(ctx, shareURL)
	}

	return &Result{
		Platform: model.PlatformXiaohongshu,
		Author:   author,
		Items:    items,
		Headers:  xhsHeaders(),
	}, nil
}

func (p *XHS) fetchAuthorFromPage(ctx context.Context, shareURL string) string {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, shareURL, nil)
	if err != nil {
		return ""
	}
	request.Header.Set("User-Agent", xhsPageUserAgent)
	request.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	request.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	if p.cookie != "" {
		request.Header.Set("Cookie", p.cookie)
	}

	response, err := p.client.Do(request)
	if err != nil {
		return ""
	}
	body, err := readLimitedBody(response)
	if err != nil || response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return ""
	}
	return parseXHSAuthorFromHTML(body)
}

func parseXHSAuthorFromHTML(body []byte) string {
	if match := xhsPageAuthorPattern.FindSubmatch(body); len(match) > 1 {
		if author := unquoteJSONString(match[1]); author != "" {
			return author
		}
	}
	if match := xhsPageAuthorLoosePattern.FindSubmatch(body); len(match) > 1 {
		return unquoteJSONString(match[1])
	}
	return ""
}

func unquoteJSONString(raw []byte) string {
	var value string
	if err := json.Unmarshal([]byte(`"`+string(raw)+`"`), &value); err != nil {
		return ""
	}
	return strings.TrimSpace(value)
}

// xhsStructuredItems uses the explicit image/Live Photo/video pairing from the
// enhanced parser. Video covers printed from imageList[0] are intentionally
// skipped: LiveHub saves the video itself, not a duplicate cover photo.
func xhsStructuredItems(rawItems []xhsStructuredItem) []model.MediaItem {
	if len(rawItems) == 0 {
		return nil
	}
	builder := &itemBuilder{seen: make(map[string]struct{})}

	for _, item := range rawItems {
		switch strings.ToLower(strings.TrimSpace(item.Type)) {
		case "image":
			imageURL := strings.TrimSpace(item.ImageURL)
			if imageURL == "" {
				imageURL = strings.TrimSpace(item.OriginalURL)
			}
			motionURL := strings.TrimSpace(item.LivePhotoVideoURL)

			if item.IsVideoCover || item.IsRedundantCover {
				continue
			}
			switch {
			case imageURL != "" && item.IsLivePhoto && motionURL != "":
				builder.livePhoto(imageURL, motionURL)
			case imageURL != "":
				builder.image(imageURL)
			case motionURL != "":
				builder.video(motionURL)
			}
		case "video":
			videoURL := strings.TrimSpace(item.VideoURL)
			if videoURL == "" {
				videoURL = strings.TrimSpace(item.VideoFallbackURL)
			}
			builder.video(videoURL)
		}
	}

	return builder.items
}

// xhsItems classifies the flat picUrlArray returned by xhs_pic_download.
//
// The upstream pushes still images first, then one motion video per Live Photo
// (in image order), and finally the note video for plain video notes. There is
// no explicit type flag, so we use the documented ordering:
//   - equal counts (or one extra video): pair leading images with leading videos
//   - otherwise: keep images and videos as standalone items instead of guessing
//
// A single video note with one cover image and one video is indistinguishable
// from a single Live Photo and is treated as a Live Photo.
func xhsItems(rawURLs []string) []model.MediaItem {
	var images, videos []string
	seen := make(map[string]struct{}, len(rawURLs))

	for _, raw := range rawURLs {
		link := normalizeMediaURL(raw)
		if link == "" {
			continue
		}
		if _, exists := seen[link]; exists {
			continue
		}
		seen[link] = struct{}{}
		if looksLikeVideoURL(link) {
			videos = append(videos, link)
		} else {
			images = append(images, link)
		}
	}

	if len(images) == 0 {
		items := make([]model.MediaItem, 0, len(videos))
		for _, video := range videos {
			items = append(items, model.MediaItem{Type: model.MediaTypeVideo, VideoURL: video})
		}
		return items
	}
	if len(videos) == 0 {
		items := make([]model.MediaItem, 0, len(images))
		for _, image := range images {
			items = append(items, model.MediaItem{Type: model.MediaTypeImage, ImageURL: image})
		}
		return items
	}

	if len(videos) == len(images) || len(videos) == len(images)+1 {
		items := make([]model.MediaItem, 0, len(images)+len(videos)-min(len(images), len(videos)))
		for index := range images {
			items = append(items, model.MediaItem{
				Type:     model.MediaTypeLivePhoto,
				ImageURL: images[index],
				VideoURL: videos[index],
			})
		}
		for index := len(images); index < len(videos); index++ {
			items = append(items, model.MediaItem{Type: model.MediaTypeVideo, VideoURL: videos[index]})
		}
		return items
	}

	items := make([]model.MediaItem, 0, len(images)+len(videos))
	for _, image := range images {
		items = append(items, model.MediaItem{Type: model.MediaTypeImage, ImageURL: image})
	}
	for _, video := range videos {
		items = append(items, model.MediaItem{Type: model.MediaTypeVideo, VideoURL: video})
	}
	return items
}

func looksLikeVideoURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	path := strings.ToLower(parsed.Path)
	for _, extension := range []string{".mp4", ".mov", ".m4v", ".webm", ".m3u8"} {
		if strings.HasSuffix(path, extension) {
			return true
		}
	}
	host := strings.ToLower(parsed.Hostname())
	return strings.Contains(host, "sns-video") ||
		strings.Contains(host, "video") ||
		strings.Contains(path, "/stream/")
}
