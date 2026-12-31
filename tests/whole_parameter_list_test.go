// Copyright 2022-2025 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package tests

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/pb33f/libopenapi"
	"github.com/pb33f/libopenapi/datamodel/low"
	"github.com/pb33f/libopenapi/what-changed/model"
	"github.com/pb33f/testify/assert"
	"github.com/pb33f/testify/require"
)

func TestWholeParameterListChanges(t *testing.T) {
	for _, version := range []string{"2.0", "3.0.3", "3.1.0"} {
		for _, level := range []string{"operation", "path"} {
			for _, emptyMode := range []string{"absent", "empty"} {
				t.Run(fmt.Sprintf("%s/%s/%s", version, level, emptyMode), func(t *testing.T) {
					build := func(params []any) libopenapi.Document {
						path := map[string]any{}
						op := map[string]any{"responses": map[string]any{"200": map[string]any{"description": "ok"}}}
						path["get"] = op
						doc := map[string]any{
							"info":  map[string]any{"title": "Pets", "version": "1"},
							"paths": map[string]any{"/pets": path},
						}
						if version == "2.0" {
							doc["swagger"] = version
						} else {
							doc["openapi"] = version
						}
						all := []any{
							map[string]any{"name": "limit", "in": "query", "type": "string"},
							map[string]any{"name": "token", "in": "header", "required": true, "type": "string"},
						}
						if version != "2.0" {
							for _, p := range all {
								m := p.(map[string]any)
								delete(m, "type")
								m["schema"] = map[string]any{"type": "string"}
							}
						}
						for i, p := range params {
							if p == "ref" {
								if version == "2.0" {
									params[i] = map[string]any{"$ref": "#/parameters/Limit"}
								} else {
									params[i] = map[string]any{"$ref": "#/components/parameters/Limit"}
									doc["components"] = map[string]any{"parameters": map[string]any{"Limit": all[0]}}
								}
							} else if n, ok := p.(int); ok {
								params[i] = all[n]
							}
						}
						target := op
						if level == "path" {
							target = path
						}
						if params != nil {
							target["parameters"] = params
						}
						if version == "2.0" {
							doc["parameters"] = map[string]any{"Limit": all[0]}
						}
						b, err := json.Marshal(doc)
						require.NoError(t, err)
						d, err := libopenapi.NewDocument(b)
						require.NoError(t, err)
						return d
					}
					compare := func(a, b []any) []*model.Change {
						diff, err := libopenapi.CompareDocuments(build(a), build(b))
						require.NoError(t, err)
						var out []*model.Change
						for _, c := range diff.GetAllChanges() {
							if c.Property == "parameters" {
								out = append(out, c)
							}
						}
						return out
					}
					var empty []any
					if emptyMode == "empty" {
						empty = []any{}
					}

					removed := compare([]any{"ref", 1}, empty)
					added := compare(empty, []any{"ref", 1})
					for _, direction := range []struct {
						changes []*model.Change
						kind    int
					}{{removed, model.ObjectRemoved}, {added, model.ObjectAdded}} {
						require.Len(t, direction.changes, 2)
						seen := map[string]bool{}
						for _, c := range direction.changes {
							assert.Equal(t, direction.kind, c.ChangeType)
							name := c.Original
							obj := c.OriginalObject
							if direction.kind == model.ObjectAdded {
								name = c.New
								obj = c.NewObject
							}
							p, ok := obj.(low.SharedParameters)
							require.True(t, ok, "change should contain the individual parameter")
							assert.Equal(t, name, p.GetName().Value)
							seen[name] = true
							switch name {
							case "limit":
								assert.Equal(t, "query", c.ParameterIn)
								assert.Equal(t, direction.kind == model.ObjectRemoved, c.Breaking)
							case "token":
								assert.Equal(t, "header", c.ParameterIn)
								assert.True(t, c.Breaking)
							default:
								t.Errorf("unexpected parameter %q", name)
							}
						}
						assert.Equal(t, map[string]bool{"limit": true, "token": true}, seen)
					}

					partial := compare([]any{0, 1}, []any{0})
					require.Len(t, partial, 1)
					assert.Equal(t, model.ObjectRemoved, partial[0].ChangeType)
					assert.Equal(t, "token", partial[0].Original)

					assert.Empty(t, compare(empty, nil))
				})
			}
		}
	}
}
