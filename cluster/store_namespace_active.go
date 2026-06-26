//                           _       _
// __      _____  __ ___   ___  __ _| |_ ___
// \ \ /\ / / _ \/ _` \ \ / / |/ _` | __/ _ \
//  \ V  V /  __/ (_| |\ V /| | (_| | ||  __/
//   \_/\_/ \___|\__,_| \_/ |_|\__,_|\__\___|
//
//  Copyright © 2016 - 2026 Weaviate B.V. All rights reserved.
//
//  CONTACT: hello@weaviate.io
//

package cluster

import (
	"github.com/weaviate/weaviate/usecases/auth/authentication"
	"github.com/weaviate/weaviate/usecases/auth/authorization/conv"
	"github.com/weaviate/weaviate/usecases/namespaces"
	"github.com/weaviate/weaviate/usecases/schema/namespacing"
)

// requireNamespaceActive returns nil for an empty namespace,
// [namespaces.ErrNamespaceGone] when the namespace does not exist, or
// [namespaces.ErrNamespaceDeleting] when it exists but is not active.
func requireNamespaceActive(exister namespaces.Exister, namespace string) error {
	if namespace == "" {
		return nil
	}
	if !exister.Exists(namespace) {
		return namespaces.ErrNamespaceGone
	}
	if exister.IsActive(namespace) {
		return nil
	}
	return namespaces.ErrNamespaceDeleting
}

// subjectNamespace returns the namespace of a type-prefixed grouping subject
// (e.g. "db:customer1:bob" -> "customer1"), or "" for a global, unprefixed, or
// non-db/oidc subject. Mirrors the derivation in Manager.NamespaceLocalRBAC.
func subjectNamespace(subject string) string {
	user, prefix, err := conv.GetUserAndPrefix(subject)
	if err != nil {
		return ""
	}
	switch prefix {
	case string(authentication.AuthTypeDb), string(authentication.AuthTypeOIDC):
		return namespacing.NamespaceFromQualified(user)
	default:
		// "group:" subjects carry no namespace.
		return ""
	}
}
