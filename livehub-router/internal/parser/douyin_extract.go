package parser

import (
	"strings"

	"github.com/p4ccu/LiveHub/livehub-router/internal/model"
)

// douyinItems accepts both the minimal v4 shape (data.type + image_data /
// video_data) and the raw aweme_detail shape. The raw shape is required to
// notice Douyin Live Photos, where an image entry carries its own motion video.
func douyinItems(payload, detail map[string]any) []model.MediaItem {
	builder := &itemBuilder{seen: make(map[string]struct{})}

	// dtk 5.x returns a normalized Content object: media.images / media.video.
	media := mapValue(detail, "media")
	if media == nil {
		media = mapValue(payload, "media")
	}

	// With include_raw=true dtk also returns the untouched aweme_detail under
	// raw. That is the only place Douyin Live Photo motion URLs appear.
	rawDetail := detail
	if raw := mapValue(detail, "raw"); raw != nil {
		if aweme := mapValue(raw, "aweme_detail"); aweme != nil {
			rawDetail = aweme
		} else {
			rawDetail = raw
		}
	}

	images := sliceValue(rawDetail["images"])
	if len(images) == 0 {
		if post := mapValue(rawDetail, "image_post_info"); post != nil {
			images = sliceValue(post["images"])
		}
	}
	rawHasImages := len(images) > 0
	for _, raw := range images {
		switch typed := raw.(type) {
		case string:
			builder.image(typed)
		case map[string]any:
			imageURL := firstURLFrom(typed,
				"url_list", "download_url_list",
				"display_image", "origin_image", "image", "url", "urls",
			)
			motionURL := douyinMotionURL(typed)
			switch {
			case imageURL != "" && motionURL != "":
				builder.livePhoto(imageURL, motionURL)
			case imageURL != "":
				builder.image(imageURL)
			case motionURL != "":
				builder.video(motionURL)
			}
		}
	}

	// Raw image entries are richer (they carry Live Photo motion videos). Only
	// fall back to the normalized image list when raw images are unavailable.
	if !rawHasImages && media != nil {
		for _, raw := range sliceValue(media["images"]) {
			switch typed := raw.(type) {
			case string:
				builder.image(typed)
			case map[string]any:
				builder.image(firstURLFrom(typed, "url", "urls"))
			}
		}
	}

	if imageData := mapValue(payload, "image_data"); imageData != nil {
		for _, link := range stringSlice(imageData["no_watermark_image_list"]) {
			builder.image(link)
		}
	}

	if downloads := mapValue(payload, "downloads"); downloads != nil {
		for _, link := range stringSlice(downloads["images"]) {
			builder.image(link)
		}
		builder.video(firstURLFrom(downloads, "video", "video_url", "nwm_video_url"))
	}

	// Image albums and Live Photo posts often carry an unrelated BGM or
	// carousel stream; only accept those fallback videos for actual video notes.
	isVideoNote := strings.EqualFold(firstString(payload, "type"), "video") ||
		strings.EqualFold(firstString(payload, "kind"), "video")

	if video := mapValue(rawDetail, "video"); video != nil {
		if !builder.hasImages() || isVideoNote {
			builder.video(bestDouyinVideoURL(video))
		}
	}

	if videoData := mapValue(payload, "video_data"); videoData != nil {
		builder.video(firstString(videoData,
			"nwm_video_url_HQ", "nwm_video_url",
			"wm_video_url_HQ", "wm_video_url",
		))
	}

	if !builder.hasVideo() && (!builder.hasImages() || isVideoNote) {
		builder.video(douyinMediaVideo(media))
	}

	if !builder.hasImages() || isVideoNote {
		builder.video(firstURLFrom(payload,
			"nwm_video_url_HQ", "nwm_video_url", "video_url", "play_url",
		))
	}

	return builder.items
}

// douyinMediaVideo selects the highest-bitrate watermark-free stream from the
// normalized dtk 5.x Media object.
func douyinMediaVideo(media map[string]any) string {
	if media == nil {
		return ""
	}

	var (
		bestLink string
		bestRate = -1.0
	)
	for _, raw := range sliceValue(media["streams"]) {
		stream, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if watermark, _ := stream["watermark"].(bool); watermark {
			continue
		}
		link := firstURLFrom(stream, "url", "urls")
		if link == "" {
			continue
		}
		bitrate := numberValue(stream["bitrate"])
		if bestLink == "" || bitrate > bestRate {
			bestLink = link
			bestRate = bitrate
		}
	}
	if bestLink != "" {
		return bestLink
	}

	if video := mapValue(media, "video"); video != nil {
		return firstURLFrom(video, "url", "urls")
	}
	return ""
}

// douyinMotionURL finds the motion part of a Douyin Live Photo image entry.
func douyinMotionURL(image map[string]any) string {
	for _, key := range []string{
		"video", "live_photo", "live_photo_video", "motion_video", "video_url",
	} {
		value, ok := image[key]
		if !ok || value == nil {
			continue
		}
		switch typed := value.(type) {
		case string:
			if strings.HasPrefix(typed, "http://") || strings.HasPrefix(typed, "https://") {
				return typed
			}
			if urls := urlsFromValue(typed, 0); len(urls) > 0 {
				return urls[0]
			}
		case map[string]any:
			if link := bestDouyinVideoURL(typed); link != "" {
				return link
			}
			if link := firstURLFrom(typed, "url_list", "play_addr", "download_addr"); link != "" {
				return link
			}
		}
	}
	return ""
}

// bestDouyinVideoURL picks the highest bitrate play address. Unlike
// download_addr, play_addr is the no-watermark stream.
func bestDouyinVideoURL(video map[string]any) string {
	if rates := sliceValue(video["bit_rate"]); len(rates) > 0 {
		var (
			bestLink string
			bestRate = -1.0
		)
		for _, raw := range rates {
			rate, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			link := firstURLFrom(rate, "play_addr", "PlayAddr", "playAddr", "play_addr_265")
			if link == "" {
				continue
			}
			bitrate := numberValue(rate["bit_rate"])
			if bitrate < 0 {
				bitrate = numberValue(rate["bitRate"])
			}
			if bestLink == "" || bitrate > bestRate {
				bestLink = link
				bestRate = bitrate
			}
		}
		if bestLink != "" {
			return bestLink
		}
	}

	for _, key := range []string{
		"play_addr_h264", "play_addr", "PlayAddr", "playAddr",
		"play_addr_265", "download_addr", "downloadAddr",
	} {
		if link := firstURLFrom(video, key); link != "" {
			return link
		}
	}
	return ""
}
