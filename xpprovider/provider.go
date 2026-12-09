// Copyright 2026 The provider-anthropic Authors
// SPDX-License-Identifier: Apache-2.0

// Package xpprovider exports the provider constructor for provider-anthropic,
// a Crossplane provider generated with Upjet. Upjet runs the provider
// in-process and must import it, and Go does not let another module import
// the internal package that holds NewProvider.
package xpprovider

import (
	"github.com/hashicorp/terraform-plugin-framework/provider"

	"github.com/anthropics/terraform-provider-anthropic/internal"
)

// GetProvider returns the Terraform Plugin Framework provider at the given
// version, as the provider binary's main package builds it.
func GetProvider(version string) provider.Provider {
	return internal.NewProvider(version)()
}
