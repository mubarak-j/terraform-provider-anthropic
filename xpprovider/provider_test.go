// Copyright 2026 The provider-anthropic Authors
// SPDX-License-Identifier: Apache-2.0

package xpprovider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
)

func TestGetProvider(t *testing.T) {
	p := GetProvider("test")
	resp := &provider.MetadataResponse{}
	p.Metadata(context.Background(), provider.MetadataRequest{}, resp)
	if resp.Version != "test" {
		t.Fatalf("version = %q, want %q", resp.Version, "test")
	}
	if len(p.Resources(context.Background())) == 0 {
		t.Fatal("provider has no resources")
	}
}
