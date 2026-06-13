package imdb

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// titleTypes lists the JSON-LD @type values we recognise on title pages.
var titleTypes = []string{
	"Movie", "TVSeries", "TVEpisode", "TVMiniSeries", "TVMovie", "VideoGame",
}

// TitleByID fetches a title detail page by IMDB id or full URL.
// Accepts either "tt0111161" or "https://www.imdb.com/title/tt0111161/".
func (c *Client) TitleByID(ctx context.Context, idOrURL string) (TitleDetail, error) {
	id := extractID(idOrURL)
	if id == "" {
		return TitleDetail{}, fmt.Errorf("could not extract title ID from %q", idOrURL)
	}
	rawURL := c.baseURL + "/title/" + id + "/"
	body, err := c.get(ctx, rawURL)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return TitleDetail{}, fmt.Errorf("title %s: %w", id, ErrNotFound)
		}
		return TitleDetail{}, fmt.Errorf("title %s: %w", id, err)
	}
	return parseTitleDetail(body)
}

// parseTitleDetail extracts the TitleDetail from a title page body.
func parseTitleDetail(body []byte) (TitleDetail, error) {
	var m map[string]any
	var parseErr error
	for _, t := range titleTypes {
		m, parseErr = extractJSONLD(body, t)
		if parseErr == nil {
			break
		}
	}
	if m == nil {
		return TitleDetail{}, fmt.Errorf("no recognised title JSON-LD: %w", parseErr)
	}

	rawURL := strField(m, "@id")
	id := extractID(rawURL)

	// Ensure canonical URL.
	if rawURL == "" {
		rawURL = "https://www.imdb.com/title/" + id + "/"
	} else if !strings.HasSuffix(rawURL, "/") {
		rawURL += "/"
	}

	name := strField(m, "name")
	typ := strField(m, "@type")
	desc := strField(m, "description")
	datePublished := strField(m, "datePublished")
	duration := strField(m, "duration")
	lang := strField(m, "inLanguage")
	keywords := strField(m, "keywords")

	var year string
	if len(datePublished) >= 4 {
		year = datePublished[:4]
	}

	var rating, votes string
	if ar, ok := m["aggregateRating"].(map[string]any); ok {
		rv := floatField(ar, "ratingValue")
		if rv != 0 {
			rating = fmt.Sprintf("%.1f", rv)
		}
		rc := floatField(ar, "ratingCount")
		if rc != 0 {
			votes = fmt.Sprintf("%d", int(rc))
		}
	}

	genre := joinGenres(anySlice(m, "genre"), 3)

	directors := namesFromSlice(anySlice(m, "director"), 0)
	actors := namesFromSlice(anySlice(m, "actor"), 10)

	var kws []string
	if keywords != "" {
		for _, k := range strings.Split(keywords, ",") {
			k = strings.TrimSpace(k)
			if k != "" {
				kws = append(kws, k)
			}
		}
	}

	// Try to find country.
	var country string
	if cocs, ok := m["countryOfOrigin"].([]any); ok && len(cocs) > 0 {
		if co, ok := cocs[0].(map[string]any); ok {
			country = strField(co, "name")
		}
	}

	return TitleDetail{
		ID:          id,
		Name:        name,
		Type:        typ,
		Year:        year,
		Rating:      rating,
		Votes:       votes,
		Genre:       genre,
		Description: desc,
		Directors:   directors,
		Actors:      actors,
		Keywords:    kws,
		Duration:    duration,
		Language:    lang,
		Country:     country,
		URL:         rawURL,
	}, nil
}
