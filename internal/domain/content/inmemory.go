package content

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// generateSlug generates a URL-friendly slug from text
func generateSlug(text string) string {
	slug := ""
	for _, r := range text {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			slug += string(r)
		} else if r >= 'A' && r <= 'Z' {
			slug += string(r + 32) // Convert to lowercase
		} else if r == ' ' || r == '_' {
			slug += "-"
		}
	}
	return slug
}

// InMemoryTagRepository is an in-memory implementation of TagRepository
type InMemoryTagRepository struct {
	tags         map[int64]*Tag
	contentTags  map[int64][]int64 // contentID -> tagIDs
	nextID       int64
	mu           sync.RWMutex
}

// NewInMemoryTagRepository creates a new in-memory tag repository
func NewInMemoryTagRepository() TagRepository {
	return &InMemoryTagRepository{
		tags:        make(map[int64]*Tag),
		contentTags: make(map[int64][]int64),
		nextID:      1,
	}
}

func (r *InMemoryTagRepository) Create(ctx context.Context, tag *Tag) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if tag.ID == 0 {
		tag.ID = r.nextID
		r.nextID++
	}
	tag.CreatedAt = time.Now()
	tag.UpdatedAt = time.Now()
	r.tags[tag.ID] = tag
	return nil
}

func (r *InMemoryTagRepository) GetByID(ctx context.Context, id int64) (*Tag, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tag, exists := r.tags[id]
	if !exists {
		return nil, fmt.Errorf("tag not found: %d", id)
	}
	return tag, nil
}

func (r *InMemoryTagRepository) GetBySlug(ctx context.Context, slug string) (*Tag, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, tag := range r.tags {
		if tag.Slug == slug {
			return tag, nil
		}
	}
	return nil, fmt.Errorf("tag not found by slug: %s", slug)
}

func (r *InMemoryTagRepository) GetByName(ctx context.Context, name string) (*Tag, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, tag := range r.tags {
		if tag.Name == name {
			return tag, nil
		}
	}
	return nil, fmt.Errorf("tag not found by name: %s", name)
}

func (r *InMemoryTagRepository) FindOrCreate(ctx context.Context, name string) (*Tag, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Try to find existing tag
	for _, tag := range r.tags {
		if tag.Name == name {
			return tag, nil
		}
	}

	// Create new tag
	tag := &Tag{
		ID:        r.nextID,
		Name:      name,
		Slug:      generateSlug(name),
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	r.nextID++
	r.tags[tag.ID] = tag
	return tag, nil
}

func (r *InMemoryTagRepository) Update(ctx context.Context, tag *Tag) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tags[tag.ID]; !exists {
		return fmt.Errorf("tag not found: %d", tag.ID)
	}
	tag.UpdatedAt = time.Now()
	r.tags[tag.ID] = tag
	return nil
}

func (r *InMemoryTagRepository) Delete(ctx context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tags[id]; !exists {
		return fmt.Errorf("tag not found: %d", id)
	}
	delete(r.tags, id)
	return nil
}

func (r *InMemoryTagRepository) List(ctx context.Context, activeOnly bool) ([]*Tag, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tags := make([]*Tag, 0)
	for _, tag := range r.tags {
		if !activeOnly || tag.IsActive {
			tags = append(tags, tag)
		}
	}
	return tags, nil
}

func (r *InMemoryTagRepository) GetPopular(ctx context.Context, limit int) ([]*Tag, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tags := make([]*Tag, 0)
	for _, tag := range r.tags {
		if tag.IsActive {
			tags = append(tags, tag)
		}
	}
	if len(tags) > limit {
		tags = tags[:limit]
	}
	return tags, nil
}

func (r *InMemoryTagRepository) UpdateContentCount(ctx context.Context, id int64, delta int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	tag, exists := r.tags[id]
	if !exists {
		return fmt.Errorf("tag not found: %d", id)
	}
	tag.ContentCount += int64(delta)
	tag.UpdatedAt = time.Now()
	return nil
}

func (r *InMemoryTagRepository) GetByContentID(ctx context.Context, contentID int64) ([]*Tag, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tagIDs, exists := r.contentTags[contentID]
	if !exists {
		return []*Tag{}, nil
	}

	tags := make([]*Tag, 0, len(tagIDs))
	for _, tagID := range tagIDs {
		if tag, ok := r.tags[tagID]; ok {
			tags = append(tags, tag)
		}
	}
	return tags, nil
}

func (r *InMemoryTagRepository) AddContentTag(ctx context.Context, contentID, tagID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tags[tagID]; !exists {
		return fmt.Errorf("tag not found: %d", tagID)
	}

	r.contentTags[contentID] = append(r.contentTags[contentID], tagID)
	return nil
}

func (r *InMemoryTagRepository) RemoveContentTag(ctx context.Context, contentID, tagID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	tagIDs, exists := r.contentTags[contentID]
	if !exists {
		return nil
	}

	newTagIDs := make([]int64, 0, len(tagIDs))
	for _, id := range tagIDs {
		if id != tagID {
			newTagIDs = append(newTagIDs, id)
		}
	}
	r.contentTags[contentID] = newTagIDs
	return nil
}

func (r *InMemoryTagRepository) RemoveAllContentTags(ctx context.Context, contentID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.contentTags, contentID)
	return nil
}
