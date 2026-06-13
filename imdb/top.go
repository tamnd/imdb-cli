package imdb

import (
	"context"
	"fmt"
	"strings"
)

// chartPaths maps chart names to URL paths.
var chartPaths = map[string]string{
	"top":     "/chart/top/",
	"toptv":   "/chart/toptv/",
	"popular": "/chart/moviemeter/",
}

// Chart fetches a named chart and returns up to limit Title records.
// name must be one of "top", "toptv", or "popular".
func (c *Client) Chart(ctx context.Context, name string, limit int) ([]Title, error) {
	path, ok := chartPaths[name]
	if !ok {
		return nil, fmt.Errorf("unknown chart %q", name)
	}
	rawURL := c.baseURL + path
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, fmt.Errorf("chart %s: %w", name, err)
	}
	return parseItemList(body, limit)
}

// parseItemList extracts the ItemList JSON-LD from an IMDB chart page body.
func parseItemList(body []byte, limit int) ([]Title, error) {
	m, err := extractJSONLD(body, "ItemList")
	if err != nil {
		return nil, fmt.Errorf("ItemList JSON-LD: %w", err)
	}

	elements, _ := m["itemListElement"].([]any)
	if len(elements) == 0 {
		return nil, fmt.Errorf("empty itemListElement in ItemList")
	}

	var out []Title
	for _, el := range elements {
		item, ok := el.(map[string]any)
		if !ok {
			continue
		}
		t, err := listItemToTitle(item)
		if err != nil {
			continue
		}
		out = append(out, t)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}

func listItemToTitle(el map[string]any) (Title, error) {
	rank := int(floatField(el, "position"))

	inner, ok := el["item"].(map[string]any)
	if !ok {
		return Title{}, fmt.Errorf("missing item")
	}

	rawURL := strField(inner, "@id")
	id := extractID(rawURL)
	if id == "" {
		return Title{}, fmt.Errorf("missing @id")
	}

	// Ensure canonical URL ends with slash.
	if rawURL == "" {
		rawURL = "https://www.imdb.com/title/" + id + "/"
	} else if !strings.HasSuffix(rawURL, "/") {
		rawURL += "/"
	}

	name := strField(inner, "name")
	typ := strField(inner, "@type")
	desc := strField(inner, "description")

	var rating, votes string
	if ar, ok := inner["aggregateRating"].(map[string]any); ok {
		rv := floatField(ar, "ratingValue")
		if rv != 0 {
			rating = fmt.Sprintf("%.1f", rv)
		}
		rc := floatField(ar, "ratingCount")
		if rc != 0 {
			votes = fmt.Sprintf("%d", int(rc))
		}
	}

	genre := joinGenres(anySlice(inner, "genre"), 3)

	return Title{
		Rank:        rank,
		ID:          id,
		Name:        name,
		Rating:      rating,
		Votes:       votes,
		Genre:       genre,
		Type:        typ,
		Description: desc,
		URL:         rawURL,
	}, nil
}
