/*
Copyright (c) 2023-2024 Dell Inc., or its subsidiaries. All Rights Reserved.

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

package provider

import (
	"context"
	powerscale "dell/powerscale-go-client"
	"fmt"
	"regexp"
	"strings"
	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/helper"
	"terraform-provider-powerscale/powerscale/models"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &UserResource{}
	_ resource.ResourceWithConfigure   = &UserResource{}
	_ resource.ResourceWithImportState = &UserResource{}
)

// userRenameDetail explains why a name change fails the plan: OneFS cannot rename a user, and
// deleting it to create it under the new name would be a new user with a new SID and UID.
const userRenameDetail = "OneFS cannot rename a user, so changing name is not allowed. Deleting the user and " +
	"creating it under the new name would make a new user with a new SID and UID: its files, ACLs, group memberships and roles would not " +
	"follow it. To use another name: remove this resource (delete its block and apply, or terraform destroy " +
	"-target), then create a powerscale_user with the new name and the required configuration (set uid to keep the same UID)."

// userRenameNote documents the restriction in the resource description.
const userRenameNote = " Renaming is not supported: OneFS cannot rename a user. Changing name fails the plan; to use " +
	"another name, delete this resource and create a new powerscale_user with the required configuration. The new " +
	"user gets a new SID and UID unless they are set, so its files, ACLs, group memberships and roles do not carry over."

// NewUserResource creates a new resource.
func NewUserResource() resource.Resource {
	return &UserResource{}
}

// UserResource defines the resource implementation.
type UserResource struct {
	client *client.Client
}

// Metadata describes the resource arguments.
func (r *UserResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

// Schema describes the resource arguments.
func (r *UserResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "This resource is used to manage the User entity of PowerScale Array. We can Create, Update and Delete the User using this resource. We can also import an existing User from PowerScale array. PowerScale User allows you to authenticate through a local authentication provider. Remote users are restricted to read-only operations." + userRenameNote,
		Description:         "This resource is used to manage the User entity of PowerScale Array. We can Create, Update and Delete the User using this resource. We can also import an existing User from PowerScale array. PowerScale User allows you to authenticate through a local authentication provider. Remote users are restricted to read-only operations." + userRenameNote,

		Attributes: map[string]schema.Attribute{
			"query_force": schema.BoolAttribute{
				Description:         "If true, skip validation checks when creating user. Need to be true, when changing user UID.",
				MarkdownDescription: "If true, skip validation checks when creating user. Need to be true, when changing user UID.",
				Optional:            true,
			},
			"query_zone": schema.StringAttribute{
				Description:         "Specifies the zone that the object belongs to. Cannot be updated.",
				MarkdownDescription: "Specifies the zone that the object belongs to. Cannot be updated.",
				Optional:            true,
			},
			"query_provider": schema.StringAttribute{
				Description:         "Specifies the provider type. Cannot be updated.",
				MarkdownDescription: "Specifies the provider type. Cannot be updated.",
				Optional:            true,
			},
			"provider_name": schema.StringAttribute{
				Description:         "Specifies the authentication provider that the object belongs to.",
				MarkdownDescription: "Specifies the authentication provider that the object belongs to.",
				Computed:            true,
				// the zone's local provider is renamed with the zone
				PlanModifiers: []planmodifier.String{helper.UseStringStateUnlessChanged(path.Root("query_zone"))},
			},
			"id": schema.StringAttribute{
				Description:         "Specifies the user ID.",
				MarkdownDescription: "Specifies the user ID.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Description:         "Specifies a user name. Cannot be updated: changing it fails the plan, as OneFS cannot rename a user. To use another name, delete this resource and create a new user.",
				MarkdownDescription: "Specifies a user name. Cannot be updated: changing it fails the plan, as OneFS cannot rename a user. To use another name, delete this resource and create a new user.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{helper.RejectStringChange(userRenameDetail)},
			},
			"uid": schema.Int64Attribute{
				Description:         "Specifies a numeric user identifier.",
				MarkdownDescription: "Specifies a numeric user identifier.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"email": schema.StringAttribute{
				Description:         "Specifies an email address.",
				MarkdownDescription: "Specifies an email address.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"enabled": schema.BoolAttribute{
				Description:         "If true, the authenticated user is enabled. Defaults to false, unlike OneFS (which enables new users): an active account must say so with enabled = true.",
				MarkdownDescription: "If true, the authenticated user is enabled. Defaults to `false`, unlike OneFS (which enables new users): an active account must say so with `enabled = true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"expiry": schema.Int64Attribute{
				Description:         "Specifies the Unix Epoch time at which the authenticated user will expire.",
				MarkdownDescription: "Specifies the Unix Epoch time at which the authenticated user will expire.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"gecos": schema.StringAttribute{
				Description:         "Specifies the GECOS value, which is usually the full name.",
				MarkdownDescription: "Specifies the GECOS value, which is usually the full name.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"home_directory": schema.StringAttribute{
				Description:         "Specifies a home directory for the user.",
				MarkdownDescription: "Specifies a home directory for the user.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"password": schema.StringAttribute{
				Description:         "Sets or Changes the password for the user. Deprecated: the value is stored in clear in the Terraform state, use password_wo and password_wo_version instead.",
				MarkdownDescription: "Sets or Changes the password for the user. Deprecated: the value is stored in clear in the Terraform state, use `password_wo` and `password_wo_version` instead.",
				Optional:            true,
				Sensitive:           true,
				DeprecationMessage:  "The password is stored in clear in the Terraform state. Use password_wo and password_wo_version instead (Terraform 1.11 or later).",
				Validators: []validator.String{
					stringvalidator.PreferWriteOnlyAttribute(path.MatchRoot("password_wo")),
					stringvalidator.ConflictsWith(path.MatchRoot("password_wo")),
				},
			},
			"password_wo": schema.StringAttribute{
				Description:         "Write-only password for the user: never stored in the Terraform plan or state (Terraform 1.11 or later). It is sent to the cluster on creation and whenever password_wo_version changes.",
				MarkdownDescription: "Write-only password for the user: never stored in the Terraform plan or state (Terraform 1.11 or later). It is sent to the cluster on creation and whenever `password_wo_version` changes.",
				Optional:            true,
				Sensitive:           true,
				WriteOnly:           true,
			},
			"password_wo_version": schema.Int64Attribute{
				Description:         "Version of password_wo. Change it (for example increment it) to send a new password_wo to the cluster.",
				MarkdownDescription: "Version of `password_wo`. Change it (for example increment it) to send a new `password_wo` to the cluster.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.AlsoRequires(path.MatchRoot("password_wo")),
				},
			},
			"password_expires": schema.BoolAttribute{
				Description:         "If true, the password is allowed to expire.",
				MarkdownDescription: "If true, the password is allowed to expire.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"prompt_password_change": schema.BoolAttribute{
				Description:         "If true, Prompts the user to change their password at the next login.",
				MarkdownDescription: "If true, Prompts the user to change their password at the next login.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"shell": schema.StringAttribute{
				Description:         "Specifies a path to the shell for the user.",
				MarkdownDescription: "Specifies a path to the shell for the user.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"unlock": schema.BoolAttribute{
				Description:         "If true, the user account should be unlocked.",
				MarkdownDescription: "If true, the user account should be unlocked.",
				Optional:            true,
			},
			"roles": schema.ListAttribute{
				Description:         "List of roles, the user is assigned.",
				MarkdownDescription: "List of roles, the user is assigned.",
				ElementType:         types.StringType,
				Optional:            true,
			},
			"primary_group": schema.StringAttribute{
				Description:         "Specifies the name of the primary group.",
				MarkdownDescription: "Specifies the name of the primary group.",
				Computed:            true,
				Optional:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"dn": schema.StringAttribute{
				Description:         "Specifies a principal name for the user.",
				MarkdownDescription: "Specifies a principal name for the user.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"dns_domain": schema.StringAttribute{
				Description:         "Specifies the DNS domain.",
				MarkdownDescription: "Specifies the DNS domain.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain": schema.StringAttribute{
				Description:         "Specifies the domain that the object is part of. Cannot be updated.",
				MarkdownDescription: "Specifies the domain that the object is part of. Cannot be updated.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"expired": schema.BoolAttribute{
				Description:         "If true, the authenticated user has expired.",
				MarkdownDescription: "If true, the authenticated user has expired.",
				Computed:            true,
			},
			"gid": schema.ObjectAttribute{
				Description:         "Specifies a group identifier.",
				MarkdownDescription: "Specifies a group identifier.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Object{helper.UseStateUnlessChanged(path.Root("primary_group"))},
				AttributeTypes: map[string]attr.Type{
					"name": types.StringType,
					"id":   types.StringType,
					"type": types.StringType,
				},
			},
			"primary_group_sid": schema.ObjectAttribute{
				Description:         "Specifies the persona of the primary group.",
				MarkdownDescription: "Specifies the persona of the primary group.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Object{helper.UseStateUnlessChanged(path.Root("primary_group"))},
				AttributeTypes: map[string]attr.Type{
					"name": types.StringType,
					"id":   types.StringType,
					"type": types.StringType,
				},
			},
			"sam_account_name": schema.StringAttribute{
				Description:         "Specifies a user name.",
				MarkdownDescription: "Specifies a user name.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"sid": schema.StringAttribute{
				Description:         "Specifies a security identifier. Cannot be updated.",
				MarkdownDescription: "Specifies a security identifier. Cannot be updated.",
				Computed:            true,
				Optional:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Validators: []validator.String{
					stringvalidator.RegexMatches(
						regexp.MustCompile(`^SID`), "must start with 'SID:'",
					),
				},
			},
			"type": schema.StringAttribute{
				Description:         "Specifies the object type.",
				MarkdownDescription: "Specifies the object type.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"upn": schema.StringAttribute{
				Description:         "Specifies a principal name for the user.",
				MarkdownDescription: "Specifies a principal name for the user.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"generated_gid": schema.BoolAttribute{
				Description:         "If true, the GID was generated.",
				MarkdownDescription: "If true, the GID was generated.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"generated_uid": schema.BoolAttribute{
				Description:         "If true, the UID was generated.",
				MarkdownDescription: "If true, the UID was generated.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"generated_upn": schema.BoolAttribute{
				Description:         "If true, the UPN was generated.",
				MarkdownDescription: "If true, the UPN was generated.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"locked": schema.BoolAttribute{
				Description:         "If true, indicates that the account is locked.",
				MarkdownDescription: "If true, indicates that the account is locked.",
				Computed:            true,
			},
			"password_expired": schema.BoolAttribute{
				Description:         "If true, the password has expired.",
				MarkdownDescription: "If true, the password has expired.",
				Computed:            true,
			},
			"user_can_change_password": schema.BoolAttribute{
				Description:         "Specifies whether the password for the user can be changed.",
				MarkdownDescription: "Specifies whether the password for the user can be changed.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"max_password_age": schema.Int64Attribute{
				Description:         "Specifies the maximum time in seconds allowed before the password expires.",
				MarkdownDescription: "Specifies the maximum time in seconds allowed before the password expires.",
				Computed:            true,
			},
			"password_expiry": schema.Int64Attribute{
				Description:         "Specifies the time in Unix Epoch seconds that the password will expire.",
				MarkdownDescription: "Specifies the time in Unix Epoch seconds that the password will expire.",
				Computed:            true,
			},
			"password_last_set": schema.Int64Attribute{
				Description:         "Specifies the last time the password was set.",
				MarkdownDescription: "Specifies the last time the password was set.",
				Computed:            true,
			},
		},
	}
}

// Configure configures the resource.
func (r *UserResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	pscaleClient, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *http.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = pscaleClient
}

// Create allocates the resource.
func (r *UserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "Creating User resource...")
	var plan models.UserResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var roleList []string
	if !plan.Roles.IsNull() && !plan.Roles.IsUnknown() {
		diags := plan.Roles.ElementsAs(ctx, &roleList, false)
		if diags.HasError() {
			resp.Diagnostics.Append(diags...)
			return
		}
	}

	userName := plan.Name.ValueString()
	var passwordWO types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password_wo"), &passwordWO)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := helper.CreateUser(ctx, r.client, &plan, helper.KnownStringPointer(passwordWO))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Error creating the User - %s", userName),
			err.Error(),
		)
		return
	}

	if diags := helper.UpdateUserRoles(ctx, r.client, &models.UserResourceModel{}, &plan); diags.HasError() {
		resp.Diagnostics.Append(diags...)
	}

	result, err := helper.GetUserWithZone(ctx, r.client, userName, plan.QueryZone.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Error getting the User - %s", userName),
			err.Error(),
		)
		return
	}

	// parse user response to state user model
	helper.UpdateUserResourceState(&plan, result.Users[0], nil)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	tflog.Info(ctx, "Done with Create User resource")
}

// Read reads the resource state.
func (r *UserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Info(ctx, "Reading User resource")
	var plan models.UserResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	userName := plan.Name.ValueString()
	result, err := helper.GetUserWithZone(ctx, r.client, userName, plan.QueryZone.ValueString())
	if err != nil {
		if helper.IsNotFound(err) {
			tflog.Info(ctx, "object not found on the cluster, removing it from the state")
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Error getting the User - %s", userName),
			err.Error(),
		)
		return
	}

	roles, roleErr := helper.GetAllRolesWithZone(ctx, r.client, plan.QueryZone.ValueString())
	if roleErr != nil {
		resp.Diagnostics.AddError("Error getting the list of PowerScale Roles", roleErr.Error())
	}

	user := result.Users[0]
	// user password reset
	if user.PasswordLastSet == 0 {
		if !user.PromptPasswordChange && !user.PasswordExpires {
			plan.Password = types.StringValue("password_reset=true")
		}
	}
	// parse user response to state user model
	helper.UpdateUserResourceState(&plan, user, roles)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	tflog.Info(ctx, "Done with Read User resource")
}

// Update updates the resource state.
func (r *UserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Info(ctx, "Updating User resource...")
	// Read Terraform plan into the model
	var plan models.UserResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Read Terraform state into the model
	var state models.UserResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	userName := state.Name.ValueString()
	var passwordWO *string
	if !plan.PasswordWOVersion.Equal(state.PasswordWOVersion) {
		var configured types.String
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password_wo"), &configured)...)
		if resp.Diagnostics.HasError() {
			return
		}
		passwordWO = helper.KnownStringPointer(configured)
	}
	if err := helper.UpdateUser(ctx, r.client, &state, &plan, passwordWO); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Error updating the User - %s", userName),
			err.Error(),
		)
		return
	}

	if diags := helper.UpdateUserRoles(ctx, r.client, &state, &plan); diags.HasError() {
		resp.Diagnostics.Append(diags...)
	}

	result, err := helper.GetUserWithZone(ctx, r.client, userName, plan.QueryZone.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Error getting the User - %s", userName),
			err.Error(),
		)
		return
	}
	if plan.PromptPasswordChange.ValueBool() != result.Users[0].PromptPasswordChange {
		if !plan.PromptPasswordChange.ValueBool() {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Error updating the User - %s", userName),
				"Need to update User Password to disable prompt_password_change.",
			)
		} else {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Error updating the User - %s", userName),
				"may not enable prompt_password_change when updating User Password.",
			)
		}
		return
	}

	// parse user response to state user model
	helper.UpdateUserResourceState(&plan, result.Users[0], nil)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete deletes the resource.
func (r *UserResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Info(ctx, "Deleting User resource")
	var state models.UserResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// remove user from roles
	var roleList []string
	state.Roles.ElementsAs(ctx, &roleList, false)
	for _, role := range roleList {
		_ = helper.RemoveUserRoleWithZone(ctx, r.client, role, state.UID.ValueInt64(), state.QueryZone.ValueString())
	}

	if err := helper.DeleteUserWithZone(ctx, r.client, state.Name.ValueString(), state.QueryZone.ValueString()); err != nil && !helper.IsNotFound(err) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Error deleting the User - %s", state.Name.ValueString()),
			err.Error(),
		)
		return
	}

	resp.State.RemoveResource(ctx)
	tflog.Info(ctx, "Done with Delete User resource")
}

// ImportState imports the resource state.
func (r *UserResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	tflog.Info(ctx, "Importing User resource")
	var state models.UserResourceModel

	var zoneID string
	userName := req.ID
	//requestID format is zoneID:userName
	if strings.Contains(userName, ":") {
		params := strings.Split(userName, ":")
		userName = strings.Trim(params[1], " ")
		zoneID = strings.Trim(params[0], " ")
	}

	var roles []powerscale.V1AuthRoleExtended
	var roleErr error
	roles, roleErr = helper.GetAllRolesWithZone(ctx, r.client, zoneID)
	if roleErr != nil {
		resp.Diagnostics.AddError("Error getting the list of PowerScale Roles.", roleErr.Error())
		return
	}

	result, err := helper.GetUserWithZone(ctx, r.client, userName, zoneID)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Error getting the User - %s", userName),
			err.Error(),
		)
		return
	}

	// parse user response to state user model
	helper.UpdateUserResourceState(&state, result.Users[0], roles)
	if zoneID != "" {
		state.QueryZone = types.StringValue(zoneID)
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	tflog.Info(ctx, "Done with Import User resource")
}
