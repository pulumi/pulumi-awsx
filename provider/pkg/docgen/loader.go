// Copyright 2026, Pulumi Corporation.
// Licensed under the Apache License, Version 2.0.
package docgen

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/blang/semver"

	"github.com/pulumi/pulumi/pkg/v3/codegen/schema"
)

// localLoader preserves RawLoader, allowing the RPC server and its clients to
// avoid eagerly binding and re-encoding whole AWS dependency graphs. Published
// descriptions remain untouched. Only conversion-only copies are stripped.
type localLoader struct {
	schema.ReferenceLoader
	name           string
	version        *semver.Version
	pkg            schema.PackageReference
	raw            []byte
	mutex          sync.Mutex
	dependencies   map[string][]byte
	byRawHash      map[[32]byte][]byte
	refsMutex      sync.Mutex
	refs           map[string]schema.PackageReference
	refsByResolved map[resolvedRefKey]schema.PackageReference
}

type resolvedRefKey struct {
	name             string
	version          string
	rawHash          [32]byte
	parameterization string
}

var _ schema.RawLoader = (*localLoader)(nil)

func newLocalLoader(spec *schema.PackageSpec, fallback schema.ReferenceLoader) (*localLoader, error) {
	raw, err := json.Marshal(spec)
	if err != nil {
		return nil, err
	}
	raw, err = conversionSchema(raw)
	if err != nil {
		return nil, err
	}
	var partial schema.PartialPackageSpec
	if err := json.Unmarshal(raw, &partial); err != nil {
		return nil, err
	}
	l := &localLoader{
		ReferenceLoader: fallback,
		raw:             raw,
		dependencies:    map[string][]byte{},
		byRawHash:       map[[32]byte][]byte{},
		refs:            map[string]schema.PackageReference{},
		refsByResolved:  map[resolvedRefKey]schema.PackageReference{},
	}
	pkg, err := schema.ImportPartialSpec(partial, nil, l)
	if err != nil {
		return nil, err
	}
	// Cache Name/Version up front: PartialPackage.Name() and Version() lock pkg.m,
	// which is already held when Definition() resolves cross-package refs via l.
	l.name = pkg.Name()
	l.version = pkg.Version()
	l.pkg = pkg
	return l, nil
}

func (l *localLoader) packageIdentity() (string, *semver.Version) {
	if l.name != "" || l.pkg == nil {
		return l.name, l.version
	}
	return l.pkg.Name(), l.pkg.Version()
}

func (l *localLoader) LoadPackageReferenceV2(
	ctx context.Context,
	descriptor *schema.PackageDescriptor,
) (schema.PackageReference, error) {
	pkgName, pkgVersion := l.packageIdentity()
	if descriptor.Name != pkgName {
		key, err := json.Marshal(descriptor)
		if err != nil {
			return nil, err
		}
		paramKey, err := marshalParameterization(descriptor.Parameterization)
		if err != nil {
			return nil, err
		}
		l.refsMutex.Lock()
		defer l.refsMutex.Unlock()
		if ref, ok := l.refs[string(key)]; ok {
			return ref, nil
		}
		raw, ok, err := l.LoadRawSchemaBytes(ctx, descriptor)
		if err != nil {
			return nil, err
		}
		if l.refs == nil {
			l.refs = map[string]schema.PackageReference{}
		}
		if l.refsByResolved == nil {
			l.refsByResolved = map[resolvedRefKey]schema.PackageReference{}
		}
		var ref schema.PackageReference
		var resolvedKey resolvedRefKey
		if ok {
			var partial schema.PartialPackageSpec
			if err := json.Unmarshal(raw, &partial); err != nil {
				return nil, err
			}
			resolvedKey = resolvedRefKey{
				name:             partial.Name,
				version:          partial.Version,
				rawHash:          sha256.Sum256(raw),
				parameterization: paramKey,
			}
			if existing, found := l.refsByResolved[resolvedKey]; found {
				l.refs[string(key)] = existing
				return existing, nil
			}
			ref, err = schema.ImportPartialSpec(partial, nil, l)
			if err != nil {
				return nil, err
			}
		} else {
			ref, err = l.ReferenceLoader.LoadPackageReferenceV2(ctx, descriptor)
			if err != nil {
				return nil, err
			}
			var ver string
			if v := ref.Version(); v != nil {
				ver = v.String()
			}
			resolvedKey = resolvedRefKey{
				name:             ref.Name(),
				version:          ver,
				parameterization: paramKey,
			}
			if existing, found := l.refsByResolved[resolvedKey]; found {
				l.refs[string(key)] = existing
				return existing, nil
			}
		}
		l.refs[string(key)] = ref
		l.refsByResolved[resolvedKey] = ref
		return ref, nil
	}
	if descriptor.Parameterization != nil {
		return nil, fmt.Errorf("documentation examples cannot parameterize %s", pkgName)
	}
	if descriptor.Version != nil && (pkgVersion == nil || !descriptor.Version.EQ(*pkgVersion)) {
		return nil, fmt.Errorf(
			"example requests %s version %s, not the supplied local schema version %v",
			pkgName,
			descriptor.Version,
			pkgVersion,
		)
	}
	return l.pkg, nil
}

func (l *localLoader) LoadPackageReference(name string, version *semver.Version) (schema.PackageReference, error) {
	return l.LoadPackageReferenceV2(context.Background(), &schema.PackageDescriptor{Name: name, Version: version})
}

func (l *localLoader) LoadPackageV2(
	ctx context.Context,
	descriptor *schema.PackageDescriptor,
) (*schema.Package, error) {
	ref, err := l.LoadPackageReferenceV2(ctx, descriptor)
	if err != nil {
		return nil, err
	}
	return ref.Definition()
}

func (l *localLoader) LoadPackage(name string, version *semver.Version) (*schema.Package, error) {
	return l.LoadPackageV2(context.Background(), &schema.PackageDescriptor{Name: name, Version: version})
}

func (l *localLoader) LoadRawSchemaBytes(
	ctx context.Context,
	descriptor *schema.PackageDescriptor,
) ([]byte, bool, error) {
	pkgName, _ := l.packageIdentity()
	if descriptor.Name == pkgName {
		if _, err := l.LoadPackageReferenceV2(ctx, descriptor); err != nil {
			return nil, false, err
		}
		return l.raw, true, nil
	}
	rawLoader, ok := l.ReferenceLoader.(schema.RawLoader)
	if !ok {
		return nil, false, nil
	}
	key, err := json.Marshal(descriptor)
	if err != nil {
		return nil, false, err
	}
	// Serialize dependency preparation to avoid concurrent full-schema copies.
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if l.dependencies == nil {
		l.dependencies = map[string][]byte{}
	}
	if l.byRawHash == nil {
		l.byRawHash = map[[32]byte][]byte{}
	}
	if cached, ok := l.dependencies[string(key)]; ok {
		return cached, true, nil
	}
	raw, ok, err := rawLoader.LoadRawSchemaBytes(ctx, descriptor)
	if err != nil || !ok {
		return raw, ok, err
	}
	rawHash := sha256.Sum256(raw)
	if slim, ok := l.byRawHash[rawHash]; ok {
		l.dependencies[string(key)] = slim
		return slim, true, nil
	}
	slim, err := conversionSchema(raw)
	if err != nil {
		return nil, false, err
	}
	fmt.Fprintf(
		os.Stderr,
		"Prepared %s conversion schema: %.1f MiB -> %.1f MiB\n",
		descriptor.Name,
		float64(len(raw))/(1<<20),
		float64(len(slim))/(1<<20),
	)
	l.byRawHash[rawHash] = slim
	l.dependencies[string(key)] = slim
	if descriptor.Version == nil {
		var header struct {
			Version string `json:"version"`
		}
		if err := json.Unmarshal(slim, &header); err == nil && header.Version != "" {
			if parsed, err := semver.ParseTolerant(header.Version); err == nil {
				resolvedDesc := *descriptor
				resolvedDesc.Version = &parsed
				if resolvedKey, err := json.Marshal(&resolvedDesc); err == nil {
					l.dependencies[string(resolvedKey)] = slim
				}
			}
		}
	}
	return slim, true, nil
}

func marshalParameterization(p *schema.ParameterizationDescriptor) (string, error) {
	if p == nil {
		return "", nil
	}
	b, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// conversionSchema removes documentation only at schema-defined locations. A
// recursive deletion of keys named "description" would incorrectly delete real
// input properties with that name. Types, defaults, secrets and language metadata
// must be preserved for correct generated examples.
func conversionSchema(raw []byte) ([]byte, error) {
	var spec schema.PackageSpec
	if err := json.Unmarshal(raw, &spec); err != nil {
		return nil, err
	}
	stripObject := func(object *schema.ObjectTypeSpec) {
		if object == nil {
			return
		}
		object.Description = ""
		for name, property := range object.Properties {
			property.Description = ""
			object.Properties[name] = property
		}
	}
	spec.Description = ""
	for name, resource := range spec.Resources {
		stripObject(&resource.ObjectTypeSpec)
		stripObject(resource.StateInputs)
		for name, property := range resource.InputProperties {
			property.Description = ""
			resource.InputProperties[name] = property
		}
		spec.Resources[name] = resource
	}
	if spec.Provider != nil {
		stripObject(&spec.Provider.ObjectTypeSpec)
		stripObject(spec.Provider.StateInputs)
		for name, property := range spec.Provider.InputProperties {
			property.Description = ""
			spec.Provider.InputProperties[name] = property
		}
	}
	for name, typ := range spec.Types {
		stripObject(&typ.ObjectTypeSpec)
		for i := range typ.Enum {
			typ.Enum[i].Description = ""
		}
		spec.Types[name] = typ
	}
	for name, function := range spec.Functions {
		function.Description = ""
		stripObject(function.Inputs)
		stripObject(function.Outputs)
		if function.ReturnType != nil {
			stripObject(function.ReturnType.ObjectTypeSpec)
		}
		spec.Functions[name] = function
	}
	for name, property := range spec.Config.Variables {
		property.Description = ""
		spec.Config.Variables[name] = property
	}
	return json.Marshal(spec)
}
