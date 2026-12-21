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
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// UseStateUnlessChanged keeps the prior state value of a computed object while the string attribute it
// derives from (for example gid from primary_group) is not configured or configured unchanged. Unlike
// UseStateForUnknown, the value becomes unknown again as soon as its source changes.
func UseStateUnlessChanged(source path.Path) planmodifier.Object {
	return useStateUnlessChanged{source: source}
}

type useStateUnlessChanged struct {
	source path.Path
}

func (m useStateUnlessChanged) Description(_ context.Context) string {
	return fmt.Sprintf("Keeps the prior state value while %s is unchanged.", m.source)
}

func (m useStateUnlessChanged) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m useStateUnlessChanged) PlanModifyObject(ctx context.Context, req planmodifier.ObjectRequest, resp *planmodifier.ObjectResponse) {
	if req.StateValue.IsNull() || !req.PlanValue.IsUnknown() || req.ConfigValue.IsUnknown() {
		return
	}
	if sourceUnchanged(ctx, req.Config, req.State, m.source) {
		resp.PlanValue = req.StateValue
	}
}

// UseStringStateUnlessChanged is UseStateUnlessChanged for a computed string (for example the
// provider_name of a user, which follows its zone).
func UseStringStateUnlessChanged(source path.Path) planmodifier.String {
	return useStringStateUnlessChanged{source: source}
}

type useStringStateUnlessChanged struct {
	source path.Path
}

func (m useStringStateUnlessChanged) Description(_ context.Context) string {
	return fmt.Sprintf("Keeps the prior state value while %s is unchanged.", m.source)
}

func (m useStringStateUnlessChanged) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m useStringStateUnlessChanged) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.StateValue.IsNull() || !req.PlanValue.IsUnknown() || req.ConfigValue.IsUnknown() {
		return
	}
	if sourceUnchanged(ctx, req.Config, req.State, m.source) {
		resp.PlanValue = req.StateValue
	}
}

// RejectStringChange fails the plan when the attribute of an existing object changes. It is meant
// for values OneFS cannot update where replacing the object is not a safe substitute (a renamed
// user would be a new account with a new SID and UID), so the practitioner must delete and create
// the object explicitly. detail explains why and how.
func RejectStringChange(detail string) planmodifier.String {
	return rejectStringChange{detail: detail}
}

type rejectStringChange struct {
	detail string
}

func (m rejectStringChange) Description(_ context.Context) string {
	return "Fails the plan when the value of an existing object changes: " + m.detail
}

func (m rejectStringChange) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m rejectStringChange) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	// Creation, destruction and values only known at apply time are not changes of an existing object.
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() || req.StateValue.IsNull() || req.PlanValue.IsUnknown() ||
		req.PlanValue.Equal(req.StateValue) {
		return
	}
	resp.Diagnostics.AddAttributeError(req.Path,
		fmt.Sprintf("%s cannot be changed from %s to %s", req.Path, req.StateValue, req.PlanValue), m.detail)
}

// sourceUnchanged reports whether the string attribute at source is not configured, or configured
// to its prior state value. The plan handed to a plan modifier is the one before any modifier ran:
// a computed source that is not configured is still unknown there, so compare the configuration.
func sourceUnchanged(ctx context.Context, config tfsdk.Config, state tfsdk.State, source path.Path) bool {
	var configured, prior types.String
	if d := config.GetAttribute(ctx, source, &configured); d.HasError() {
		return false
	}
	if d := state.GetAttribute(ctx, source, &prior); d.HasError() {
		return false
	}
	return !configured.IsUnknown() && (configured.IsNull() || configured.Equal(prior))
}
