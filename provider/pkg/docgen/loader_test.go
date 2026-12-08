// Copyright 2026, Pulumi Corporation.
// Licensed under the Apache License, Version 2.0.
package docgen

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/blang/semver"

	"github.com/pulumi/pulumi/pkg/v3/codegen/schema"
	codegenrpc "github.com/pulumi/pulumi/sdk/v3/proto/go/codegen"
)

func TestConversionSchemaPreservesAPIAndSource(t *testing.T) {
	raw := []byte(
		`{
  "name": "fixture",
  "description": "package prose",
  "language": {
    "go": {"importBasePath":"example.com/fixture"}
  },
  "resources": {
    "fixture:index:Thing": {
      "description": "resource prose",
      "inputProperties": {
        "description": {
          "type": "string",
          "description": "input prose",
          "secret": true,
          "default": "default text"
        }
      },
      "requiredInputs": [
        "description"
      ],
      "properties": {
        "description": {
          "type": "string",
          "description": "output prose"
        }
      }
    }
  },
  "types": {
    "fixture:index:Settings": {
      "type": "object",
      "description": "type prose",
      "properties": {
        "description": {
          "type": "string",
          "description": "nested prose"
        }
      },
      "required": [
        "description"
      ]
    }
  }
}`,
	)
	slim, err := conversionSchema(raw)
	if err != nil {
		t.Fatal(err)
	}
	var original, converted schema.PackageSpec
	if err := json.Unmarshal(raw, &original); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(slim, &converted); err != nil {
		t.Fatal(err)
	}
	if original.Resources["fixture:index:Thing"].Description != "resource prose" {
		t.Fatal("mutated the source schema")
	}
	resource := converted.Resources["fixture:index:Thing"]
	if converted.Description != "" || resource.Description != "" ||
		resource.InputProperties["description"].Description != "" {
		t.Fatal("retained conversion-only documentation")
	}
	property, ok := resource.InputProperties["description"]
	if !ok || !property.Secret || property.Default != "default text" || property.Type != "string" {
		t.Fatalf("changed a real description input: %#v", property)
	}
	if len(resource.RequiredInputs) != 1 || resource.RequiredInputs[0] != "description" {
		t.Fatal("lost required inputs")
	}
	if converted.Types["fixture:index:Settings"].Properties["description"].Type != "string" {
		t.Fatal("lost nested description property")
	}
	if string(converted.Language["go"]) != string(original.Language["go"]) {
		t.Fatal("changed language metadata")
	}
}

type rawOnlyLoader struct {
	schema.ReferenceLoader // Binding is intentionally unavailable and would panic.
	raw                    []byte
	byVersion              map[string][]byte
	calls                  int
}

func (l *rawOnlyLoader) LoadRawSchemaBytes(
	_ context.Context,
	descriptor *schema.PackageDescriptor,
) ([]byte, bool, error) {
	l.calls++
	if l.byVersion != nil && descriptor.Version != nil {
		if raw, ok := l.byVersion[descriptor.Version.String()]; ok {
			return raw, true, nil
		}
	}
	return l.raw, true, nil
}

func TestLocalLoaderServesAndCachesRawSchemasWithoutBinding(t *testing.T) {
	fallback := &rawOnlyLoader{
		raw: []byte(
			`{
  "name": "dep",
  "version": "1.0.0",
  "description": "dependency docs",
  "resources": {
    "dep:index:Role": {
      "properties": {
        "description": {
          "type": "string"
        }
      }
    }
  }
}`,
		),
	}
	spec := schema.PackageSpec{Name: "awsx", Resources: map[string]schema.ResourceSpec{
		"awsx:ecs:Thing": {
			ObjectTypeSpec: schema.ObjectTypeSpec{Properties: map[string]schema.PropertySpec{
				"role": {TypeSpec: schema.TypeSpec{Ref: "/dep/v1.0.0/schema.json#/resources/dep:index:Role"}},
			}},
		},
	}}
	loader, err := newLocalLoader(&spec, fallback)
	if err != nil {
		t.Fatal(err)
	}
	if fallback.calls != 0 {
		t.Fatal("eagerly loaded a dependency")
	}
	server := schema.NewLoaderServer(loader)
	for _, name := range []string{"awsx", "dep", "dep"} {
		response, err := server.GetSchema(context.Background(), &codegenrpc.GetSchemaRequest{Package: name})
		if err != nil {
			t.Fatal(err)
		}
		var served schema.PackageSpec
		if err := json.Unmarshal(response.Schema, &served); err != nil {
			t.Fatal(err)
		}
		if served.Name != name || served.Description != "" {
			t.Fatalf("incorrect raw schema for %s", name)
		}
	}
	if fallback.calls != 1 {
		t.Fatalf("dependency prepared %d times", fallback.calls)
	}
}

func TestLocalLoaderCachesExternalPackageReferencesWithoutDeadlock(t *testing.T) {
	fallback := &rawOnlyLoader{
		raw: []byte(`{
  "name": "dep",
  "version": "1.0.0",
  "description": "dependency docs",
  "resources": {
    "dep:index:Role": {
      "description": "role docs",
      "properties": {
        "arn": {
          "type": "string",
          "description": "arn docs"
        }
      }
    }
  }
}`),
	}
	spec := schema.PackageSpec{Name: "awsx", Resources: map[string]schema.ResourceSpec{
		"awsx:ecs:Thing": {
			ObjectTypeSpec: schema.ObjectTypeSpec{Properties: map[string]schema.PropertySpec{
				"role": {TypeSpec: schema.TypeSpec{Ref: "/dep/v1.0.0/schema.json#/resources/dep:index:Role"}},
			}},
		},
	}}
	loader, err := newLocalLoader(&spec, fallback)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	ref1, err := loader.LoadPackageReferenceV2(ctx, &schema.PackageDescriptor{Name: "dep"})
	if err != nil {
		t.Fatal(err)
	}
	ref2, err := loader.LoadPackageReferenceV2(ctx, &schema.PackageDescriptor{Name: "dep"})
	if err != nil {
		t.Fatal(err)
	}
	if ref1 != ref2 {
		t.Fatalf("expected identical cached PackageReference pointer, got %p and %p", ref1, ref2)
	}
	if fallback.calls != 1 {
		t.Fatalf("expected fallback LoadRawSchemaBytes once, got %d", fallback.calls)
	}
	def, err := ref1.Definition()
	if err != nil {
		t.Fatal(err)
	}
	if def.Description != "" {
		t.Fatalf("expected stripped dependency description, got %q", def.Description)
	}
	// Resolve cross-package resource reference from awsx into dep to ensure no deadlock.
	awsxDef, err := loader.LoadPackageV2(ctx, &schema.PackageDescriptor{Name: "awsx"})
	if err != nil {
		t.Fatal(err)
	}
	var thing *schema.Resource
	for _, r := range awsxDef.Resources {
		if r.Token == "awsx:ecs:Thing" {
			thing = r
			break
		}
	}
	if thing == nil || len(thing.Properties) == 0 {
		t.Fatalf("missing awsx:ecs:Thing property")
	}

	// Unversioned and matching versioned requests must share the same PackageReference.
	v1 := semver.MustParse("1.0.0")
	refVersioned, err := loader.LoadPackageReferenceV2(ctx, &schema.PackageDescriptor{Name: "dep", Version: &v1})
	if err != nil {
		t.Fatal(err)
	}
	if ref1 != refVersioned {
		t.Fatalf("expected unversioned and v1.0.0 refs to share pointer, got %p and %p", ref1, refVersioned)
	}
	if fallback.calls != 1 {
		t.Fatalf("expected no additional raw schema fetch for resolved v1.0.0, got %d calls", fallback.calls)
	}

	// Reverse order (versioned first, then unversioned) and distinct versions.
	v2 := semver.MustParse("2.0.0")
	fallback2 := &rawOnlyLoader{
		raw: fallback.raw,
		byVersion: map[string][]byte{
			"2.0.0": []byte(`{"name":"dep","version":"2.0.0","description":"v2 docs"}`),
		},
	}
	loader2, err := newLocalLoader(&spec, fallback2)
	if err != nil {
		t.Fatal(err)
	}
	refV1First, err := loader2.LoadPackageReferenceV2(ctx, &schema.PackageDescriptor{Name: "dep", Version: &v1})
	if err != nil {
		t.Fatal(err)
	}
	refUnversionedSecond, err := loader2.LoadPackageReferenceV2(ctx, &schema.PackageDescriptor{Name: "dep"})
	if err != nil {
		t.Fatal(err)
	}
	if refV1First != refUnversionedSecond {
		t.Fatalf("expected v1.0.0 and unversioned refs to share pointer, got %p and %p", refV1First, refUnversionedSecond)
	}
	refV2, err := loader2.LoadPackageReferenceV2(ctx, &schema.PackageDescriptor{Name: "dep", Version: &v2})
	if err != nil {
		t.Fatal(err)
	}
	if refV2 == refV1First {
		t.Fatalf("expected distinct PackageReference for v2.0.0, got same pointer %p", refV2)
	}
	if got := refV2.Version(); got == nil || got.String() != "2.0.0" {
		t.Fatalf("expected v2.0.0 version on distinct ref, got %v", got)
	}
}
