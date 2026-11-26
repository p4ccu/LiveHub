package parser

import "github.com/p4ccu/LiveHub/livehub-router/internal/model"

// itemBuilder collects media items while dropping duplicates. Shared by the
// XHS and Douyin adapters.
type itemBuilder struct {
	items []model.MediaItem
	seen  map[string]struct{}
}

func (b *itemBuilder) add(key string, item model.MediaItem) {
	if key == "" {
		return
	}
	if _, exists := b.seen[key]; exists {
		return
	}
	b.seen[key] = struct{}{}
	b.items = append(b.items, item)
}

func (b *itemBuilder) image(imageURL string) {
	imageURL = normalizeMediaURL(imageURL)
	if imageURL == "" {
		return
	}
	b.add("image|"+imageURL, model.MediaItem{Type: model.MediaTypeImage, ImageURL: imageURL})
}

func (b *itemBuilder) video(videoURL string) {
	videoURL = normalizeMediaURL(videoURL)
	if videoURL == "" {
		return
	}
	b.add("video|"+videoURL, model.MediaItem{Type: model.MediaTypeVideo, VideoURL: videoURL})
}

func (b *itemBuilder) livePhoto(imageURL, videoURL string) {
	imageURL = normalizeMediaURL(imageURL)
	videoURL = normalizeMediaURL(videoURL)
	if imageURL == "" || videoURL == "" {
		return
	}
	b.add("live|"+imageURL+"|"+videoURL, model.MediaItem{
		Type:     model.MediaTypeLivePhoto,
		ImageURL: imageURL,
		VideoURL: videoURL,
	})
}

func (b *itemBuilder) hasImages() bool {
	for _, item := range b.items {
		if item.Type == model.MediaTypeImage || item.Type == model.MediaTypeLivePhoto {
			return true
		}
	}
	return false
}

func (b *itemBuilder) hasVideo() bool {
	for _, item := range b.items {
		if item.Type == model.MediaTypeVideo {
			return true
		}
	}
	return false
}
