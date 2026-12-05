package article

// UsedImage is one image an article shows, with its preview and original
// addresses. Cover marks the publication cover.
type UsedImage struct {
	ID          string `json:"id"`
	URL         string `json:"url"`
	OriginalURL string `json:"original_url"`
	Width       int    `json:"width,omitempty"`
	Height      int    `json:"height,omitempty"`
	Format      string `json:"format,omitempty"`
	Cover       bool   `json:"cover,omitempty"`
}

// UsedImages lists the body images in document order, each once, then the
// cover when the body does not already show it. Ids missing from the
// directory are skipped because they have no address.
func UsedImages(state ContentState, images Images, coverID string) []UsedImage {
	out := []UsedImage{}
	seen := map[string]int{}
	add := func(id string, cover bool) {
		if at, ok := seen[id]; ok {
			out[at].Cover = out[at].Cover || cover
			return
		}
		info, ok := images[id]
		if !ok || info.GroupID == 0 || info.ImageName == "" {
			return
		}
		seen[id] = len(out)
		out = append(out, UsedImage{ID: id, URL: info.URL(), OriginalURL: info.OriginalURL(), Width: info.Width, Height: info.Height, Format: info.Format, Cover: cover})
	}
	for _, b := range state.Blocks {
		if b.Type != "atomic:image" {
			continue
		}
		if image, ok := b.Data["image"].(map[string]any); ok {
			id, _ := image["id"].(string)
			add(id, false)
		}
		list, _ := b.Data["images"].([]any)
		for _, item := range list {
			entry, _ := item.(map[string]any)
			id, _ := entry["id"].(string)
			add(id, false)
		}
	}
	if coverID != "" {
		add(coverID, true)
	}
	return out
}
