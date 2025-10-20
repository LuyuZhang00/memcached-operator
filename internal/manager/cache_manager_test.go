/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package manager

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestLRUPolicy(t *testing.T) {
	policy := &LRUPolicy{}

	// Test Name
	assert.Equal(t, "lru", policy.Name())

	// Test SelectForEviction
	now := time.Now()
	items := []*CacheItem{
		{Key: "item1", LastAccessTime: now.Add(-10 * time.Minute), Size: 100, AccessCount: 5},
		{Key: "item2", LastAccessTime: now.Add(-5 * time.Minute), Size: 200, AccessCount: 3},
		{Key: "item3", LastAccessTime: now.Add(-15 * time.Minute), Size: 150, AccessCount: 7},
	}

	// Should select the oldest items first (item3, then item1, then item2)
	selected := policy.SelectForEviction(items, 2)
	assert.Len(t, selected, 2)
	assert.Equal(t, "item3", selected[0].Key) // Oldest
	assert.Equal(t, "item1", selected[1].Key) // Second oldest
}

func TestLFUPolicy(t *testing.T) {
	policy := &LFUPolicy{}

	// Test Name
	assert.Equal(t, "lfu", policy.Name())

	// Test SelectForEviction
	items := []*CacheItem{
		{Key: "item1", LastAccessTime: time.Now(), Size: 100, AccessCount: 5},
		{Key: "item2", LastAccessTime: time.Now(), Size: 200, AccessCount: 3},
		{Key: "item3", LastAccessTime: time.Now(), Size: 150, AccessCount: 7},
	}

	// Should select the least frequently used items first (item2, then item1, then item3)
	selected := policy.SelectForEviction(items, 2)
	assert.Len(t, selected, 2)
	assert.Equal(t, "item2", selected[0].Key) // Least frequent
	assert.Equal(t, "item1", selected[1].Key) // Second least frequent
}
