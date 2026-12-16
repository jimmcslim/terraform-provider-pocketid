package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEveryResourceAndDataSourceIsMapped(t *testing.T) {
	attrs := providerAttributes()
	for name := range attrs {
		_, ok := mappings[name]
		assert.True(t, ok, "%s has no entry in coverage.go", name)
	}
	for name := range mappings {
		_, ok := attrs[name]
		assert.True(t, ok, "coverage.go maps %s, which the provider doesn't have", name)
	}
}

const testSpec = `{
	"paths": {
		"/api/admin/things": {
			"get": {
				"summary": "List things",
				"responses": {"200": {"content": {"application/json": {"schema": {"properties": {
					"data": {"items": {"$ref": "#/components/schemas/Thing"}},
					"pagination": {"properties": {"page": {}}}
				}}}}}}
			},
			"post": {
				"summary": "Create thing",
				"requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/ThingCreate"}}}},
				"responses": {"201": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Thing"}}}}}
			}
		},
		"/api/admin/things/{id}": {
			"get": {
				"summary": "Get thing",
				"responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Thing"}}}}}
			},
			"put": {"summary": "Replace thing"},
			"patch": {
				"summary": "Update thing",
				"requestBody": {"content": {"application/merge-patch+json": {"schema": {"properties": {"color": {}}}}}}
			},
			"delete": {"summary": "Delete thing", "tags": ["Things"]}
		},
		"/api/admin/things/{id}/labels": {
			"put": {
				"summary": "Update labels",
				"requestBody": {"content": {"application/json": {"schema": {"items": {"properties": {"key": {}, "value": {}}}}}}}
			}
		},
		"/api/admin/things/{id}/owners": {"get": {"summary": "List owners", "tags": ["Owners"]}},
		"/api/admin/application-configuration/test-email": {"post": {"summary": "Send test email"}},
		"/api/things/me": {"post": {"summary": "Update own thing"}}
	},
	"components": {"schemas": {
		"ThingCreate": {"allOf": [{"$ref": "#/components/schemas/ThingBase"}, {"properties": {
			"id": {},
			"value": {},
			"settings": {"properties": {
				"keys": {"items": {"$ref": "#/components/schemas/Key"}},
				"internal": {"properties": {"hash": {}}}
			}}
		}}]},
		"ThingBase": {"properties": {"displayName": {}, "callbackURLs": {"items": {"type": "string"}}}},
		"Thing": {"properties": {
			"id": {},
			"displayName": {},
			"parent": {"$ref": "#/components/schemas/Thing"},
			"settings": {"properties": {"keys": {"items": {"$ref": "#/components/schemas/Key"}}}}
		}},
		"Key": {"properties": {"issuer": {}, "subject": {}}}
	}}
}`

func TestReport(t *testing.T) {
	var api spec
	require.NoError(t, json.Unmarshal([]byte(testSpec), &api))

	mappings := map[string]mapping{
		"pocketid_thing": {
			routes: []string{"POST /api/admin/things", "PATCH /api/admin/things/{id}", "PUT /api/admin/things/{id}/labels"},
			nested: map[string]string{"PUT /api/admin/things/{id}/labels": "labels"},
			renamed: map[string]string{
				"settings.keys": "keys",
				"parent":        "parent_id",
			},
			unsupported:  []string{"settings"},
			providerOnly: []string{"upload"},
		},
		"data.pocketid_things": {
			routes:      []string{"GET /api/admin/things"},
			renamed:     map[string]string{"data": "things"},
			unsupported: []string{"pagination"},
		},
		"data.pocketid_thing": {
			routes:  []string{"GET /api/admin/things/{id}"},
			renamed: map[string]string{"settings.keys.issuer": "issuers"},
		},
	}
	attrs := map[string]attributes{
		"pocketid_thing": {
			all:          []string{"id", "display_name", "callback_urls", "color", "labels", "keys.issuer", "upload.source", "legacy"},
			configurable: []string{"display_name", "callback_urls", "color", "labels", "keys.issuer", "upload.source", "legacy"},
		},
		"data.pocketid_things": {all: []string{"things.id"}},
		"data.pocketid_thing":  {all: []string{"id", "display_name"}},
	}

	var out strings.Builder
	require.NoError(t, report(&out, &api, mappings, []string{"POST /api/admin/application-configuration/test-email"}, attrs))
	got := out.String()

	for _, section := range []string{
		// id is only computed, value of the labels route doesn't count for the thing itself, and settings.keys is expected although settings is left out
		"### `pocketid_thing`\n\n- `id`\n- `settings.keys.subject`\n- `value`\n\n",
		// The page wrapper is left out, an object without attributes is listed once, and the self-referencing parent ends instead of recursing
		"### `data.pocketid_things`\n\n- `displayName`\n- `parent`\n- `settings`\n\n",
		// A renamed part of an object keeps the object's other properties listed on their own
		"### `data.pocketid_thing`\n\n- `parent`\n- `settings.keys.issuer`\n- `settings.keys.subject`\n\n",
		"## Attributes to remove\n\nPocket ID no longer has the property behind these attributes.\n\n### `pocketid_thing`\n\n- `legacy`\n\n",
		"### Things\n\n- Delete thing (`DELETE /api/admin/things/{id}`)\n\n",
		"### Owners\n\n- List owners (`GET /api/admin/things/{id}/owners`)\n",
	} {
		assert.Contains(t, got, section)
	}
	assert.Contains(t, got, "| Missing properties in resources | 3 |\n")
}

func TestReportListsOutdatedEntries(t *testing.T) {
	var api spec
	require.NoError(t, json.Unmarshal([]byte(testSpec), &api))
	mappings := map[string]mapping{"pocketid_thing": {
		routes:       []string{"POST /api/admin/things"},
		nested:       map[string]string{"PUT /api/admin/things/{id}/labels": "labels"},
		renamed:      map[string]string{"displayName": "name", "gone": "x"},
		unsupported:  []string{"settings.internal", "settings.removed"},
		providerOnly: []string{"upload", "dropped"},
	}}
	attrs := map[string]attributes{"pocketid_thing": {all: []string{"upload.source"}}}

	var out strings.Builder
	require.NoError(t, report(&out, &api, mappings, []string{"POST /api/admin/gone"}, attrs))
	assert.Contains(t, out.String(), "## Outdated entries in coverage.go\n\n"+
		"These entries no longer match anything in the API or the provider, so they should be removed before they hide something that comes to match them later.\n\n"+
		"### `pocketid_thing`\n\n"+
		"- `PUT /api/admin/things/{id}/labels` in nested isn't one of the routes\n"+
		"- `dropped` in providerOnly matches no attribute\n"+
		"- `gone` in renamed matches no property\n"+
		"- `settings.removed` in unsupported matches no property\n\n"+
		"### ignoredRoutes\n\n"+
		"- `POST /api/admin/gone` doesn't exist anymore\n")
}

func TestConfigurablePathsLeavesOutComputedAttributes(t *testing.T) {
	attrs := providerAttributes()["pocketid_client"]
	assert.Contains(t, attrs.all, "id")
	assert.NotContains(t, attrs.configurable, "id")
	assert.Contains(t, attrs.configurable, "federated_identities.issuer")
	assert.Contains(t, attrs.configurable, "client_id")
}
