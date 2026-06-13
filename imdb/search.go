package imdb

import (
	"context"
	"fmt"
	"net/url"
)

// Search fetches the IMDB find page and returns up to limit Title records.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Title, error) {
	rawURL := c.baseURL + "/find/?q=" + url.QueryEscape(query) + "&s=tt"
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, fmt.Errorf("search %q: %w", query, err)
	}
	return parseSearchResults(body, limit)
}

// parseSearchResults extracts title results from the __NEXT_DATA__ block.
func parseSearchResults(body []byte, limit int) ([]Title, error) {
	nd, err := extractNextData(body)
	if err != nil {
		return nil, fmt.Errorf("__NEXT_DATA__: %w", err)
	}

	// Navigate: props.pageProps.titleResults.results
	results, err := navResults(nd)
	if err != nil {
		return nil, err
	}

	var out []Title
	for i, raw := range results {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		t, err := searchItemToTitle(item, i+1)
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

// navResults navigates the __NEXT_DATA__ map to find the results array.
func navResults(nd map[string]any) ([]any, error) {
	props, ok := nd["props"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("missing props in __NEXT_DATA__")
	}
	pp, ok := props["pageProps"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("missing pageProps")
	}
	tr, ok := pp["titleResults"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("missing titleResults")
	}
	results, ok := tr["results"].([]any)
	if !ok {
		return nil, fmt.Errorf("missing results array")
	}
	return results, nil
}

func searchItemToTitle(item map[string]any, rank int) (Title, error) {
	id := strField(item, "id")
	if id == "" {
		return Title{}, fmt.Errorf("missing id")
	}

	var name string
	if tt, ok := item["titleText"].(map[string]any); ok {
		name = strField(tt, "text")
	}

	var typ string
	if tt, ok := item["titleType"].(map[string]any); ok {
		typ = strField(tt, "text")
	}

	var year string
	if ry, ok := item["releaseYear"].(map[string]any); ok {
		y := floatField(ry, "year")
		if y != 0 {
			year = fmt.Sprintf("%d", int(y))
		}
	}

	rawURL := "https://www.imdb.com/title/" + id + "/"

	return Title{
		Rank: rank,
		ID:   id,
		Name: name,
		Year: year,
		Type: typ,
		URL:  rawURL,
	}, nil
}
