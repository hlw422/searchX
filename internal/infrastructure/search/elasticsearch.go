package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/searchx/searchx/internal/domain/search"
)

type elasticsearchRepository struct {
	client *elasticsearch.Client
}

// ElasticsearchConfig holds Elasticsearch connection configuration
type ElasticsearchConfig struct {
	Addresses    []string `mapstructure:"addresses" yaml:"addresses"`
	Username     string   `mapstructure:"username" yaml:"username"`
	Password     string   `mapstructure:"password" yaml:"password"`
	MaxIdleConns int      `mapstructure:"max_idle_conns" yaml:"max_idle_conns"`
	MaxOpenConns int      `mapstructure:"max_open_conns" yaml:"max_open_conns"`
}

// NewElasticsearchClient creates a new Elasticsearch client from config
func NewElasticsearchClient(cfg ElasticsearchConfig) (*elasticsearch.Client, error) {
	esCfg := elasticsearch.Config{
		Addresses: cfg.Addresses,
	}

	if cfg.Username != "" {
		esCfg.Username = cfg.Username
		esCfg.Password = cfg.Password
	}

	if len(esCfg.Addresses) == 0 {
		esCfg.Addresses = []string{"http://localhost:9200"}
	}

	client, err := elasticsearch.NewClient(esCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create elasticsearch client: %w", err)
	}

	return client, nil
}

// NewESRepository creates a new Elasticsearch repository with a pre-configured client
func NewESRepository(client *elasticsearch.Client, log interface{}) search.SearchRepository {
	return &elasticsearchRepository{
		client: client,
	}
}

// NewElasticsearchRepository creates a new Elasticsearch repository
func NewElasticsearchRepository(client *elasticsearch.Client) search.SearchRepository {
	return &elasticsearchRepository{
		client: client,
	}
}

func (r *elasticsearchRepository) Search(ctx context.Context, index string, query *search.SearchQuery) (*search.SearchResult, error) {
	// Build Elasticsearch query
	esQuery := r.buildSearchQuery(query)

	// Marshal query
	queryJSON, err := json.Marshal(esQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal query: %w", err)
	}

	// Execute search
	req := esapi.SearchRequest{
		Index: []string{index},
		Body:  bytes.NewReader(queryJSON),
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, fmt.Errorf("failed to execute search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("search error: %s", res.String())
	}

	// Parse response
	var esResponse struct {
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
			Hits []struct {
				ID         string                 `json:"_id"`
				Score      float64                `json:"_score"`
				Source     map[string]interface{} `json:"_source"`
				Highlight  map[string][]string    `json:"highlight,omitempty"`
			} `json:"hits"`
		} `json:"hits"`
		Suggest map[string][]struct {
			Text    string `json:"text"`
			Options []struct {
				Text  string  `json:"text"`
				Score float64 `json:"score"`
			} `json:"options"`
		} `json:"suggest,omitempty"`
	}

	if err := json.NewDecoder(res.Body).Decode(&esResponse); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Convert to domain result
	result := &search.SearchResult{
		Total: esResponse.Hits.Total.Value,
		Page:  query.Page,
		Size:  query.Size,
		Items: make([]search.SearchResultItem, 0, len(esResponse.Hits.Hits)),
	}

	for _, hit := range esResponse.Hits.Hits {
		item := search.SearchResultItem{
			ID:         hit.ID,
			Score:      hit.Score,
			Highlights: hit.Highlight,
		}

		// Extract fields from source
		if v, ok := hit.Source["uuid"].(string); ok {
			item.UUID = v
		}
		if v, ok := hit.Source["title"].(string); ok {
			item.Title = v
		}
		if v, ok := hit.Source["summary"].(string); ok {
			item.Summary = v
		}
		if v, ok := hit.Source["content_type"].(string); ok {
			item.ContentType = v
		}
		if v, ok := hit.Source["view_count"].(float64); ok {
			item.ViewCount = int64(v)
		}
		if v, ok := hit.Source["like_count"].(float64); ok {
			item.LikeCount = int64(v)
		}
		if v, ok := hit.Source["source_url"].(string); ok {
			item.SourceURL = v
		}

		// Extract author
		if author, ok := hit.Source["author"].(map[string]interface{}); ok {
			item.Author = search.Author{}
			if v, ok := author["id"].(string); ok {
				item.Author.ID = v
			}
			if v, ok := author["name"].(string); ok {
				item.Author.Name = v
			}
		}

		// Extract tags
		if tags, ok := hit.Source["tags"].([]interface{}); ok {
			for _, tag := range tags {
				if t, ok := tag.(string); ok {
					item.Tags = append(item.Tags, t)
				}
			}
		}

		result.Items = append(result.Items, item)
	}

	return result, nil
}

func (r *elasticsearchRepository) Suggest(ctx context.Context, index string, prefix string, size int) ([]search.SearchSuggestion, error) {
	query := map[string]interface{}{
		"suggest": map[string]interface{}{
			"title-suggest": map[string]interface{}{
				"prefix": prefix,
				"completion": map[string]interface{}{
					"field": "title.autocomplete",
					"size":  size,
				},
			},
		},
	}

	queryJSON, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal query: %w", err)
	}

	req := esapi.SearchRequest{
		Index: []string{index},
		Body:  bytes.NewReader(queryJSON),
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, fmt.Errorf("failed to execute suggest: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("suggest error: %s", res.String())
	}

	var esResponse struct {
		Suggest map[string][]struct {
			Text    string `json:"text"`
			Options []struct {
				Text  string  `json:"text"`
				Score float64 `json:"score"`
			} `json:"options"`
		} `json:"suggest"`
	}

	if err := json.NewDecoder(res.Body).Decode(&esResponse); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	suggestions := make([]search.SearchSuggestion, 0)
	for _, s := range esResponse.Suggest {
		for _, opt := range s[0].Options {
			suggestions = append(suggestions, search.SearchSuggestion{
				Text:  opt.Text,
				Score: opt.Score,
			})
		}
	}

	return suggestions, nil
}

func (r *elasticsearchRepository) VectorSearch(ctx context.Context, index string, vector []float32, size int) (*search.SearchResult, error) {
	query := map[string]interface{}{
		"knn": map[string]interface{}{
			"field":          "embedding",
			"query_vector":   vector,
			"k":              size,
			"num_candidates": size * 2,
		},
		"fields":  []string{"title", "summary", "tags"},
		"_source": true,
	}

	queryJSON, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal query: %w", err)
	}

	req := esapi.SearchRequest{
		Index: []string{index},
		Body:  bytes.NewReader(queryJSON),
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, fmt.Errorf("failed to execute vector search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("vector search error: %s", res.String())
	}

	// Parse response (similar to Search method)
	var esResponse struct {
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
			Hits []struct {
				ID         string                 `json:"_id"`
				Score      float64                `json:"_score"`
				Source     map[string]interface{} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(res.Body).Decode(&esResponse); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	result := &search.SearchResult{
		Total: esResponse.Hits.Total.Value,
		Size:  size,
		Items: make([]search.SearchResultItem, 0, len(esResponse.Hits.Hits)),
	}

	for _, hit := range esResponse.Hits.Hits {
		item := search.SearchResultItem{
			ID:    hit.ID,
			Score: hit.Score,
		}

		if v, ok := hit.Source["uuid"].(string); ok {
			item.UUID = v
		}
		if v, ok := hit.Source["title"].(string); ok {
			item.Title = v
		}
		if v, ok := hit.Source["summary"].(string); ok {
			item.Summary = v
		}

		result.Items = append(result.Items, item)
	}

	return result, nil
}

func (r *elasticsearchRepository) HybridSearch(ctx context.Context, index string, query string, vector []float32, size int) (*search.SearchResult, error) {
	esQuery := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []map[string]interface{}{
					{
						"multi_match": map[string]interface{}{
							"query":  query,
							"fields": []string{"title^3", "summary^2", "content"},
						},
					},
				},
				"filter": []map[string]interface{}{
					{
						"term": map[string]interface{}{
							"status": "published",
						},
					},
				},
			},
		},
		"knn": map[string]interface{}{
			"field":          "embedding",
			"query_vector":   vector,
			"k":              size,
			"num_candidates": size * 2,
			"boost":          0.3,
		},
		"rank": map[string]interface{}{
			"rrf": map[string]interface{}{
				"window_size":   50,
				"rank_constant": 20,
			},
		},
	}

	queryJSON, err := json.Marshal(esQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal query: %w", err)
	}

	req := esapi.SearchRequest{
		Index: []string{index},
		Body:  bytes.NewReader(queryJSON),
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return nil, fmt.Errorf("failed to execute hybrid search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("hybrid search error: %s", res.String())
	}

	var esResponse struct {
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
			Hits []struct {
				ID         string                 `json:"_id"`
				Score      float64                `json:"_score"`
				Source     map[string]interface{} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(res.Body).Decode(&esResponse); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	result := &search.SearchResult{
		Total: esResponse.Hits.Total.Value,
		Size:  size,
		Items: make([]search.SearchResultItem, 0, len(esResponse.Hits.Hits)),
	}

	for _, hit := range esResponse.Hits.Hits {
		item := search.SearchResultItem{
			ID:    hit.ID,
			Score: hit.Score,
		}

		if v, ok := hit.Source["uuid"].(string); ok {
			item.UUID = v
		}
		if v, ok := hit.Source["title"].(string); ok {
			item.Title = v
		}
		if v, ok := hit.Source["summary"].(string); ok {
			item.Summary = v
		}

		result.Items = append(result.Items, item)
	}

	return result, nil
}

func (r *elasticsearchRepository) Index(ctx context.Context, index string, id string, document interface{}) error {
	body, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("failed to marshal document: %w", err)
	}

	req := esapi.IndexRequest{
		Index:      index,
		DocumentID: id,
		Body:       bytes.NewReader(body),
		Refresh:    "true",
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to index document: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("index error: %s", res.String())
	}

	return nil
}

func (r *elasticsearchRepository) BulkIndex(ctx context.Context, index string, documents map[string]interface{}) error {
	var buf bytes.Buffer

	for id, doc := range documents {
		meta := map[string]interface{}{
			"index": map[string]interface{}{
				"_index": index,
				"_id":    id,
			},
		}

		metaJSON, _ := json.Marshal(meta)
		docJSON, _ := json.Marshal(doc)

		buf.Write(metaJSON)
		buf.WriteByte('\n')
		buf.Write(docJSON)
		buf.WriteByte('\n')
	}

	req := esapi.BulkRequest{
		Body:    bytes.NewReader(buf.Bytes()),
		Refresh: "true",
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to bulk index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("bulk index error: %s", res.String())
	}

	return nil
}

func (r *elasticsearchRepository) Delete(ctx context.Context, index string, id string) error {
	req := esapi.DeleteRequest{
		Index:      index,
		DocumentID: id,
		Refresh:    "true",
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("delete error: %s", res.String())
	}

	return nil
}

func (r *elasticsearchRepository) Update(ctx context.Context, index string, id string, document interface{}) error {
	body, err := json.Marshal(map[string]interface{}{
		"doc": document,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal document: %w", err)
	}

	req := esapi.UpdateRequest{
		Index:      index,
		DocumentID: id,
		Body:       bytes.NewReader(body),
		Refresh:    "true",
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to update document: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("update error: %s", res.String())
	}

	return nil
}

func (r *elasticsearchRepository) Exists(ctx context.Context, index string, id string) (bool, error) {
	req := esapi.ExistsRequest{
		Index:      index,
		DocumentID: id,
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return false, fmt.Errorf("failed to check existence: %w", err)
	}
	defer res.Body.Close()

	return res.StatusCode == 200, nil
}

func (r *elasticsearchRepository) Count(ctx context.Context, index string, query interface{}) (int64, error) {
	body, err := json.Marshal(query)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal query: %w", err)
	}

	req := esapi.CountRequest{
		Index: []string{index},
		Body:  bytes.NewReader(body),
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return 0, fmt.Errorf("failed to count: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return 0, fmt.Errorf("count error: %s", res.String())
	}

	var countResponse struct {
		Count int64 `json:"count"`
	}

	if err := json.NewDecoder(res.Body).Decode(&countResponse); err != nil {
		return 0, fmt.Errorf("failed to decode count response: %w", err)
	}

	return countResponse.Count, nil
}

func (r *elasticsearchRepository) buildSearchQuery(query *search.SearchQuery) map[string]interface{} {
	mustClauses := []map[string]interface{}{}
	filterClauses := []map[string]interface{}{}

	// Keywords
	if len(query.Keywords) > 0 {
		keywords := strings.Join(query.Keywords, " ")
		mustClauses = append(mustClauses, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":     keywords,
				"fields":    []string{"title^3", "summary^2", "content", "tags_text"},
				"type":      "best_fields",
				"tie_breaker": 0.3,
			},
		})
	}

	// Exact phrases
	for _, phrase := range query.ExactPhrases {
		mustClauses = append(mustClauses, map[string]interface{}{
			"match_phrase": map[string]interface{}{
				"content": phrase,
			},
		})
	}

	// Exclude words
	for _, word := range query.ExcludeWords {
		mustClauses = append(mustClauses, map[string]interface{}{
			"bool": map[string]interface{}{
				"must_not": []map[string]interface{}{
					{
						"match": map[string]interface{}{
							"content": word,
						},
					},
				},
			},
		})
	}

	// Filters
	filterClauses = append(filterClauses, map[string]interface{}{
		"term": map[string]interface{}{
			"status": "published",
		},
	})
	filterClauses = append(filterClauses, map[string]interface{}{
		"term": map[string]interface{}{
			"visibility": "public",
		},
	})

	for key, value := range query.Filters {
		switch key {
		case "site":
			filterClauses = append(filterClauses, map[string]interface{}{
				"wildcard": map[string]interface{}{
					"source_url": "*" + value + "*",
				},
			})
		case "author":
			filterClauses = append(filterClauses, map[string]interface{}{
				"term": map[string]interface{}{
					"author.name.keyword": value,
				},
			})
		case "tag":
			filterClauses = append(filterClauses, map[string]interface{}{
				"term": map[string]interface{}{
					"tags": value,
				},
			})
		case "type":
			filterClauses = append(filterClauses, map[string]interface{}{
				"term": map[string]interface{}{
					"content_type": value,
				},
			})
		}
	}

	// Date range
	if query.DateRange != nil {
		dateRange := map[string]interface{}{}
		if query.DateRange.From != nil {
			dateRange["gte"] = query.DateRange.From.Format("2006-01-02")
		}
		if query.DateRange.To != nil {
			dateRange["lte"] = query.DateRange.To.Format("2006-01-02")
		}
		if len(dateRange) > 0 {
			filterClauses = append(filterClauses, map[string]interface{}{
				"range": map[string]interface{}{
					"published_at": dateRange,
				},
			})
		}
	}

	// Build final query
	boolQuery := map[string]interface{}{}
	if len(mustClauses) > 0 {
		boolQuery["must"] = mustClauses
	}
	if len(filterClauses) > 0 {
		boolQuery["filter"] = filterClauses
	}

	esQuery := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": boolQuery,
		},
		"from": (query.Page - 1) * query.Size,
		"size": query.Size,
		"highlight": map[string]interface{}{
			"fields": map[string]interface{}{
				"title":   map[string]interface{}{},
				"summary": map[string]interface{}{},
				"content": map[string]interface{}{
					"fragment_size": 200,
					"number_of_fragments": 3,
				},
			},
			"pre_tags":  []string{"<em class=\"highlight\">"},
			"post_tags": []string{"</em>"},
		},
	}

	// Sort
	if query.Sort.Field != "" {
		esQuery["sort"] = []map[string]interface{}{
			{
				query.Sort.Field: map[string]interface{}{
					"order": query.Sort.Order,
				},
			},
		}
	}

	return esQuery
}