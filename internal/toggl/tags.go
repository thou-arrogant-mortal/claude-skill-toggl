package toggl

import (
	"context"
	"fmt"
	"strings"
)

// Tags lists tags in the workspace.
func (c *Client) Tags(ctx context.Context, wsID int64) ([]Tag, error) {
	var out []Tag
	err := c.get(ctx, fmt.Sprintf("/workspaces/%d/tags", wsID), &out)
	return out, err
}

// CreateTag creates a tag.
func (c *Client) CreateTag(ctx context.Context, wsID int64, name string) (*Tag, error) {
	var out Tag
	err := c.post(ctx, fmt.Sprintf("/workspaces/%d/tags", wsID), map[string]any{"name": name}, &out)
	return &out, err
}

// UpdateTag renames a tag.
func (c *Client) UpdateTag(ctx context.Context, wsID, id int64, name string) (*Tag, error) {
	var out Tag
	err := c.put(ctx, fmt.Sprintf("/workspaces/%d/tags/%d", wsID, id), map[string]any{"name": name}, &out)
	return &out, err
}

// DeleteTag deletes a tag.
func (c *Client) DeleteTag(ctx context.Context, wsID, id int64) error {
	return c.delete(ctx, fmt.Sprintf("/workspaces/%d/tags/%d", wsID, id))
}

// ResolveTagNames takes a list of tag references (names or numeric IDs),
// creating any names that do not yet exist, and returns the canonical tag
// names. Time entries on v9 accept tags by name, so names are what we want.
func (c *Client) ResolveTagNames(ctx context.Context, wsID int64, refs []string, createMissing bool) ([]string, error) {
	if len(refs) == 0 {
		return nil, nil
	}
	existing, err := c.Tags(ctx, wsID)
	if err != nil {
		return nil, err
	}
	byName := map[string]Tag{}
	byID := map[int64]Tag{}
	for _, t := range existing {
		byName[strings.ToLower(t.Name)] = t
		byID[t.ID] = t
	}

	var names []string
	for _, ref := range refs {
		ref = strings.TrimSpace(ref)
		if ref == "" {
			continue
		}
		if id, ok := parseID(ref); ok {
			if t, found := byID[id]; found {
				names = append(names, t.Name)
				continue
			}
			return nil, fmt.Errorf("no tag with id %d in workspace %d", id, wsID)
		}
		if t, found := byName[strings.ToLower(ref)]; found {
			names = append(names, t.Name)
			continue
		}
		if !createMissing {
			return nil, fmt.Errorf("no tag named %q (pass --create-tags to create it)", ref)
		}
		created, err := c.CreateTag(ctx, wsID, ref)
		if err != nil {
			return nil, fmt.Errorf("create tag %q: %w", ref, err)
		}
		byName[strings.ToLower(created.Name)] = *created
		names = append(names, created.Name)
	}
	return names, nil
}
