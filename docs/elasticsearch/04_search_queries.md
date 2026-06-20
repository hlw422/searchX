# Elasticsearch 查询DSL 参考

## 1. 全文搜索

### 1.1 Match 查询
```json
{
  "query": {
    "match": {
      "title": {
        "query": "golang tutorial",
        "operator": "and",
        "fuzziness": "AUTO"
      }
    }
  }
}
```

### 1.2 Multi Match 查询
```json
{
  "query": {
    "multi_match": {
      "query": "golang gin",
      "fields": ["title^3", "summary^2", "content", "tags_text"],
      "type": "best_fields",
      "tie_breaker": 0.3
    }
  }
}
```

### 1.3 Bool 组合查询
```json
{
  "query": {
    "bool": {
      "must": [
        {
          "multi_match": {
            "query": "golang",
            "fields": ["title^3", "summary^2", "content"]
          }
        }
      ],
      "filter": [
        {
          "term": {
            "status": "published"
          }
        },
        {
          "term": {
            "visibility": "public"
          }
        },
        {
          "range": {
            "published_at": {
              "gte": "2025-01-01",
              "lte": "2026-12-31"
            }
          }
        }
      ],
      "should": [
        {
          "term": {
            "is_featured": true
          }
        }
      ],
      "must_not": [
        {
          "term": {
            "content_type": "code"
          }
        }
      ]
    }
  }
}
```

## 2. 搜索建议

### 2.1 Completion Suggester
```json
{
  "suggest": {
    "title-suggest": {
      "prefix": "go",
      "completion": {
        "field": "title.autocomplete",
        "size": 10,
        "skip_duplicates": true,
        "fuzzy": {
          "fuzziness": 2
        }
      }
    }
  }
}
```

### 2.2 Term Suggester (搜索纠错)
```json
{
  "suggest": {
    "text": "elastcsearch",
    "title-suggestion": {
      "term": {
        "field": "title.keyword",
        "size": 5,
        "sort": "frequency"
      }
    }
  }
}
```

## 3. 拼音搜索
```json
{
  "query": {
    "multi_match": {
      "query": "zhangsan",
      "fields": [
        "title.pinyin^2",
        "tags_text.pinyin"
      ],
      "type": "best_fields"
    }
  }
}
```

## 4. 同义词搜索
```json
{
  "query": {
    "match": {
      "content": {
        "query": "go language",
        "analyzer": "synonym_analyzer"
      }
    }
  }
}
```

## 5. 向量搜索 (KNN)
```json
{
  "knn": {
    "field": "embedding",
    "query_vector": [0.1, 0.2, ...],
    "k": 10,
    "num_candidates": 100,
    "filter": {
      "term": {
        "status": "published"
      }
    }
  },
  "fields": ["title", "summary", "tags"],
  "_source": true
}
```

## 6. 混合搜索 (BM25 + Vector)
```json
{
  "query": {
    "bool": {
      "must": [
        {
          "multi_match": {
            "query": "golang微服务",
            "fields": ["title^3", "summary^2", "content"]
          }
        }
      ],
      "filter": [
        {
          "term": {
            "status": "published"
          }
        }
      ]
    }
  },
  "knn": {
    "field": "embedding",
    "query_vector": [0.1, 0.2, ...],
    "k": 10,
    "num_candidates": 100,
    "boost": 0.3
  },
  "rank": {
    "rrf": {
      "window_size": 50,
      "rank_constant": 20
    }
  }
}
```

## 7. 聚合查询

### 7.1 搜索结果聚合
```json
{
  "size": 0,
  "aggs": {
    "by_category": {
      "terms": {
        "field": "category.name.keyword",
        "size": 20
      }
    },
    "by_content_type": {
      "terms": {
        "field": "content_type",
        "size": 10
      }
    },
    "by_date_histogram": {
      "date_histogram": {
        "field": "published_at",
        "calendar_interval": "month"
      }
    },
    "avg_view_count": {
      "avg": {
        "field": "view_count"
      }
    }
  }
}
```

### 7.2 热门搜索词聚合
```json
{
  "size": 0,
  "aggs": {
    "hot_keywords": {
      "terms": {
        "field": "query.keyword",
        "size": 100,
        "order": {
          "_count": "desc"
        }
      }
    }
  }
}
```

## 8. 高亮显示
```json
{
  "query": {
    "match": {
      "content": "golang"
    }
  },
  "highlight": {
    "fields": {
      "title": {
        "pre_tags": ["<em class=\"highlight\">"],
        "post_tags": ["</em>"],
        "fragment_size": 100,
        "number_of_fragments": 3
      },
      "summary": {
        "pre_tags": ["<em class=\"highlight\">"],
        "post_tags": ["</em>"],
        "fragment_size": 200,
        "number_of_fragments": 3
      },
      "content": {
        "pre_tags": ["<em class=\"highlight\">"],
        "post_tags": ["</em>"],
        "fragment_size": 300,
        "number_of_fragments": 5
      }
    }
  }
}
```

## 9. 排序

### 9.1 BM25相关性排序 (默认)
```json
{
  "sort": [
    "_score",
    {
      "published_at": {
        "order": "desc"
      }
    }
  ]
}
```

### 9.2 热度排序
```json
{
  "sort": [
    {
      "hot_score": {
        "order": "desc"
      }
    },
    {
      "view_count": {
        "order": "desc"
      }
    },
    "_score"
  ]
}
```

### 9.3 时间排序
```json
{
  "sort": [
    {
      "published_at": {
        "order": "desc"
      }
    }
  ]
}
```

## 10. 热度分数计算 (Painless Script)
```json
{
  "query": {
    "function_score": {
      "query": {
        "match_all": {}
      },
      "functions": [
        {
          "field_value_factor": {
            "field": "view_count",
            "factor": 0.4,
            "modifier": "log1p"
          }
        },
        {
          "field_value_factor": {
            "field": "favorite_count",
            "factor": 0.3,
            "modifier": "log1p"
          }
        },
        {
          "field_value_factor": {
            "field": "comment_count",
            "factor": 0.2,
            "modifier": "log1p"
          }
        },
        {
          "gauss": {
            "published_at": {
              "origin": "now",
              "scale": "30d",
              "decay": 0.5
            }
          }
        }
      ],
      "score_mode": "sum",
      "boost_mode": "replace"
    }
  }
}
```