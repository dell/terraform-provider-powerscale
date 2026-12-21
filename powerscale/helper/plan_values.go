/*
Copyright (c) 2026 Dell Inc., or its subsidiaries. All Rights Reserved.

Licensed under the Mozilla Public License Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://mozilla.org/MPL/2.0/


Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package helper

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The ValueXxxPointer methods of the framework types return a pointer to the zero value for an
// unknown value. An Optional+Computed attribute that is not configured is unknown in the plan, so
// sending ValueXxxPointer() to the API overwrites the cluster value with "", false or 0.
// The helpers below only return a value the practitioner (or a plan modifier) actually decided.

// IsKnown reports whether v is neither null nor unknown.
func IsKnown(v attr.Value) bool {
	return !v.IsNull() && !v.IsUnknown()
}

// Changed reports whether the planned value is known and differs from the prior state value.
func Changed(state, plan attr.Value) bool {
	return IsKnown(plan) && !state.Equal(plan)
}

// KnownStringPointer returns nil for a null or unknown value.
func KnownStringPointer(v types.String) *string {
	if !IsKnown(v) {
		return nil
	}
	return v.ValueStringPointer()
}

// KnownBoolPointer returns nil for a null or unknown value.
func KnownBoolPointer(v types.Bool) *bool {
	if !IsKnown(v) {
		return nil
	}
	return v.ValueBoolPointer()
}

// KnownInt64Pointer returns nil for a null or unknown value.
func KnownInt64Pointer(v types.Int64) *int64 {
	if !IsKnown(v) {
		return nil
	}
	return v.ValueInt64Pointer()
}

// WriteOnlyString returns the configured value of the write-only string attribute, or nil
// when it is not configured or when send is false. Write-only values only exist in the
// configuration, never in the plan or the state, so a companion "_wo_version" attribute decides
// when they are sent: always on create, on update only when that version changed.
func WriteOnlyString(ctx context.Context, config tfsdk.Config, attribute path.Path, send bool) (*string, diag.Diagnostics) {
	if !send {
		return nil, nil
	}
	var value types.String
	diags := config.GetAttribute(ctx, attribute, &value)
	if diags.HasError() {
		return nil, diags
	}
	return KnownStringPointer(value), diags
}
