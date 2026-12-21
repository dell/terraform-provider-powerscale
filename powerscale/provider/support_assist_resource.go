/*
Copyright (c) 2024 Dell Inc., or its subsidiaries. All Rights Reserved.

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
	"fmt"
	"regexp"
	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/helper"
	"terraform-provider-powerscale/powerscale/models"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource = &SupportAssistResource{}
)

// NewSupportAssistResource returns the Support Assist resource object.
func NewSupportAssistResource() resource.Resource {
	return &SupportAssistResource{}
}

// SupportAssistResource defines the resource implementation.
type SupportAssistResource struct {
	client *client.Client
}

// Configure configures the resource.
func (r *SupportAssistResource) Configure(ctx context.Context, req resource.ConfigureRequest, res *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		res.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *c.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	r.client = c
}

// Metadata describes the resource arguments.
func (r *SupportAssistResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_support_assist"
}

// ConfigValidators configures the resource validators.
func (r *SupportAssistResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		resourcevalidator.AtLeastOneOf(
			path.MatchRoot("supportassist_enabled"),
			path.MatchRoot("enable_download"),
			path.MatchRoot("contact"),
			path.MatchRoot("telemetry"),
			path.MatchRoot("automatic_case_creation"),
			path.MatchRoot("connections"),
			path.MatchRoot("enable_remote_support"),
			path.MatchRoot("accepted_terms"),
			path.MatchRoot("access_key"),
			path.MatchRoot("pin"),
			path.MatchRoot("access_key_wo"),
		),
		resourcevalidator.RequiredTogether(
			path.MatchRoot("access_key"),
			path.MatchRoot("pin"),
		),
	}
}

// ValidateConfig checks the configuration of the SupportAssist resource.
func (r *SupportAssistResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	config := models.SupportAssistModel{}
	if err := req.Config.Get(ctx, &config); err != nil {
		resp.Diagnostics.AddError(
			"Error reading configuration",
			fmt.Sprintf("unable to read configuration: %s", err),
		)
		return
	}

	// An empty contact (or an empty primary/secondary block) manages nothing: it is what
	// generating the configuration of a pristine cluster produces, so it stays valid.

	// Check if telemetry details are provided
	if !config.Telemetry.IsNull() {
		telemetry := models.Telemetry{}
		if err := config.Telemetry.As(ctx, &telemetry, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true}); err != nil {
			resp.Diagnostics.AddError(
				"Error reading telemetry configuration",
				fmt.Sprintf("unable to read telemetry configuration: %s", err),
			)
			return
		}

		if telemetry.Enabled.IsNull() && telemetry.Period.IsNull() && telemetry.Persist.IsNull() && telemetry.Threads.IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root("telemetry"),
				"Please provide at least one of the following: telemetry_threads, offline_collection_period, telemetry_enabled, telemetry_persist",
				"",
			)
		}
	}

	// Check if connection details are provided
	if !config.Connection.IsNull() {
		connection := models.Connection{}
		if err := config.Connection.As(ctx, &connection, basetypes.ObjectAsOptions{UnhandledNullAsEmpty: true, UnhandledUnknownAsEmpty: true}); err != nil {
			resp.Diagnostics.AddError(
				"Error reading connection configuration",
				fmt.Sprintf("unable to read connection configuration: %s", err),
			)
			return
		}

		if connection.Mode.IsNull() && connection.NetworkPools.IsNull() && connection.GatewayEndpoints.IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root("connections"),
				"Please provide at least one of the following: mode, network_pools, gateway_endpoints",
				"",
			)
		}

		if !connection.Mode.IsNull() && connection.Mode.ValueString() == "gateway" && !connection.GatewayEndpoints.IsNull() {
			if len(connection.GatewayEndpoints.Elements()) == 0 {
				resp.Diagnostics.AddAttributeError(
					path.Root("connections"),
					"Please define the gateway endpoints",
					"",
				)
			}
		}
	}
}

// Schema defines the schema for the resource.
func (r *SupportAssistResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "This resource is used to manage the Support Assist settings of PowerScale Array. We can Create, Update and Delete the Support Assist settings using this resource. Note that, Support Assist settings is the native functionality of PowerScale." + singletonDestroyNote + supportAssistLifecycleNote,
		Description:         "This resource is used to manage the Support Assist settings of PowerScale Array. We can Create, Update and Delete the Support Assist settings using this resource. Note that, Support Assist settings is the native functionality of PowerScale." + singletonDestroyNote + supportAssistLifecycleNote,
		Attributes:          SupportAssistResourceSchema(),
	}
}

// SupportAssistResourceSchema defines the schema for the resource.
func SupportAssistResourceSchema() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Description:         "Placeholder ID",
			MarkdownDescription: "Placeholder ID",
			Computed:            true,
			PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"supportassist_enabled": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			Description:         "Whether SupportAssist is enabled",
			MarkdownDescription: "Whether SupportAssist is enabled",
		},
		"enable_download": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			Description:         "True indicates downloads are enabled",
			MarkdownDescription: "True indicates downloads are enabled",
		},
		"contact": schema.SingleNestedAttribute{
			Optional: true,
			Computed: true,
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier.UseStateForUnknown(),
			},
			Attributes: map[string]schema.Attribute{
				"primary": schema.SingleNestedAttribute{
					Optional: true,
					Computed: true,
					Attributes: map[string]schema.Attribute{
						"phone": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							Description:         "Contact's phone number.",
							MarkdownDescription: "Contact's phone number.",
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^\+?[1-9]\d{0,2}[-\s.]?\(?\d{1,4}\)?[-\s.]?\d{1,4}[-\s.]?\d{1,9}$`), "must be a valid phone number"),
								stringvalidator.LengthAtLeast(1),
							},
						},
						"email": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							Description:         "Contact's email address.",
							MarkdownDescription: "Contact's email address.",
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
								stringvalidator.RegexMatches(regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`), "must be a valid email"),
							},
						},
						"first_name": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							Description:         "Contact's first name.",
							MarkdownDescription: "Contact's first name.",
							Validators:          []validator.String{},
						},
						"language": schema.StringAttribute{
							Optional: true,
							Computed: true,
							Validators: []validator.String{
								stringvalidator.OneOf(
									"Cs",
									"Da",
									"De",
									"El",
									"En",
									"Es",
									"es-LA",
									"Fi",
									"fr-CA",
									"He",
									"It",
									"Ja",
									"Ko",
									"Nl",
									"No",
									"Pl",
									"Pt",
									"pt-BR",
									"Ru",
									"Sk",
									"Sv",
									"Th",
									"Tr",
									"zh-CN",
									"zh-TW",
								),
								stringvalidator.LengthBetween(2, 5),
							},
						},
						"last_name": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							Description:         "Contact's last name.",
							MarkdownDescription: "Contact's last name.",
							Validators:          []validator.String{},
						},
					},
				},
				"secondary": schema.SingleNestedAttribute{
					Optional: true,
					Computed: true,
					Attributes: map[string]schema.Attribute{
						"phone": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							Description:         "Contact's phone number.",
							MarkdownDescription: "Contact's phone number.",
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^\+?[1-9]\d{0,2}[-\s.]?\(?\d{1,4}\)?[-\s.]?\d{1,4}[-\s.]?\d{1,9}$`), "must be a valid phone number"),
								stringvalidator.LengthAtLeast(1),
							},
						},
						"email": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							Description:         "Contact's email address.",
							MarkdownDescription: "Contact's email address.",
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
								stringvalidator.RegexMatches(regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`), "must be a valid email"),
							},
						},
						"first_name": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							Description:         "Contact's first name.",
							MarkdownDescription: "Contact's first name.",
							Validators:          []validator.String{},
						},
						"language": schema.StringAttribute{
							Optional: true,
							Computed: true,
							Validators: []validator.String{
								stringvalidator.OneOf(
									"Cs",
									"Da",
									"De",
									"El",
									"En",
									"Es",
									"es-LA",
									"Fi",
									"fr-CA",
									"He",
									"It",
									"Ja",
									"Ko",
									"Nl",
									"No",
									"Pl",
									"Pt",
									"pt-BR",
									"Ru",
									"Sk",
									"Sv",
									"Th",
									"Tr",
									"zh-CN",
									"zh-TW",
								),
								stringvalidator.LengthBetween(2, 5),
							},
						},
						"last_name": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							Description:         "Contact's last name.",
							MarkdownDescription: "Contact's last name.",
							Validators:          []validator.String{},
						},
					},
				},
			},
		},
		"telemetry": schema.SingleNestedAttribute{
			Optional: true,
			Computed: true,
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier.UseStateForUnknown(),
			},
			Attributes: map[string]schema.Attribute{
				"telemetry_threads": schema.Int64Attribute{
					Optional:            true,
					Computed:            true,
					Description:         "Change the number of threads for telemetry gathers",
					MarkdownDescription: "Change the number of threads for telemetry gathers",
				},
				"offline_collection_period": schema.Int64Attribute{
					Optional:            true,
					Computed:            true,
					Description:         "Change the offline collection period for when the connection to gateway is down",
					MarkdownDescription: "Change the offline collection period for when the connection to gateway is down",
				},
				"telemetry_enabled": schema.BoolAttribute{
					Optional:            true,
					Computed:            true,
					Description:         "Change the status of telemetry",
					MarkdownDescription: "Change the status of telemetry",
				},
				"telemetry_persist": schema.BoolAttribute{
					Optional:            true,
					Computed:            true,
					Description:         "Change if files are kept after upload",
					MarkdownDescription: "Change if files are kept after upload",
				},
			},
		},
		"automatic_case_creation": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			Description:         "True indicates automatic case creation is enabled",
			MarkdownDescription: "True indicates automatic case creation is enabled",
		},
		"connections": schema.SingleNestedAttribute{
			Optional: true,
			Computed: true,
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier.UseStateForUnknown(),
			},
			Attributes: map[string]schema.Attribute{
				"mode": schema.StringAttribute{
					Optional:            true,
					Computed:            true,
					Description:         "Connection Mode for SupportAssist: can be direct or via gateway",
					MarkdownDescription: "Connection Mode for SupportAssist: can be direct or via gateway",
					Validators: []validator.String{
						stringvalidator.OneOf("direct", "gateway"),
					},
				},
				"network_pools": schema.ListAttribute{
					Optional:            true,
					Computed:            true,
					Description:         "Network pools for gateway use",
					MarkdownDescription: "Network pools for gateway use",
					ElementType:         types.StringType,
					Validators: []validator.List{
						listvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
					},
				},
				"gateway_endpoints": schema.ListNestedAttribute{
					Optional:            true,
					Computed:            true,
					Description:         "Gateway details",
					MarkdownDescription: "Gateway details",
					Validators: []validator.List{
						listvalidator.SizeAtMost(2),
					},
					NestedObject: schema.NestedAttributeObject{
						Attributes: map[string]schema.Attribute{
							"port": schema.Int64Attribute{
								Optional:            true,
								Computed:            true,
								Description:         "Gateway port",
								MarkdownDescription: "Gateway port",
							},
							"validate_ssl": schema.BoolAttribute{
								Optional:            true,
								Computed:            true,
								Description:         "Whether to validate SSL for this gateway",
								MarkdownDescription: "Whether to validate SSL for this gateway",
							},
							"priority": schema.Int64Attribute{
								Optional:            true,
								Computed:            true,
								Description:         "Gateway's priority",
								MarkdownDescription: "Gateway's priority",
							},
							"use_proxy": schema.BoolAttribute{
								Optional:            true,
								Computed:            true,
								Description:         "Whether to use Proxy for this gateway",
								MarkdownDescription: "Whether to use Proxy for this gateway",
							},
							"host": schema.StringAttribute{
								Optional:            true,
								Computed:            true,
								Description:         "Gateway hostname or IPv4 address",
								MarkdownDescription: "Gateway hostname or IPv4 address",
							},
							"enabled": schema.BoolAttribute{
								Optional:            true,
								Computed:            true,
								Description:         "Whether this gateway is enabled/disabled",
								MarkdownDescription: "Whether this gateway is enabled/disabled",
							},
						},
					},
				},
			},
		},
		"enable_remote_support": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			Description:         "Allow remote support.",
			MarkdownDescription: "Allow remote support.",
		},
		"accepted_terms": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			Description:         "Set T&C accepted or rejected status",
			MarkdownDescription: "Set T&C accepted or rejected status",
		},
		"access_key": schema.StringAttribute{
			Description:         "SupportAssist access key",
			MarkdownDescription: "SupportAssist access key",
			Optional:            true,
			Sensitive:           true,
			DeprecationMessage:  "Stored in clear in the Terraform state. Use access_key_wo, pin_wo and access_key_wo_version instead (Terraform 1.11 or later).",
			Validators: []validator.String{
				// OneFS rejects keys longer than 8 bytes (Dell access keys are 8 characters).
				stringvalidator.LengthBetween(1, 8),
				stringvalidator.PreferWriteOnlyAttribute(path.MatchRoot("access_key_wo")),
				stringvalidator.ConflictsWith(path.MatchRoot("access_key_wo"), path.MatchRoot("pin_wo")),
			},
		},
		"pin": schema.StringAttribute{
			Description:         "SupportAssist pin",
			MarkdownDescription: "SupportAssist pin",
			Optional:            true,
			Sensitive:           true,
			DeprecationMessage:  "Stored in clear in the Terraform state. Use access_key_wo, pin_wo and access_key_wo_version instead (Terraform 1.11 or later).",
			Validators: []validator.String{
				stringvalidator.LengthAtLeast(1),
				stringvalidator.PreferWriteOnlyAttribute(path.MatchRoot("pin_wo")),
				stringvalidator.ConflictsWith(path.MatchRoot("access_key_wo"), path.MatchRoot("pin_wo")),
			},
		},
		"access_key_wo": schema.StringAttribute{
			Description:         "Write-only SupportAssist access key: never stored in the Terraform plan or state (Terraform 1.11 or later). Sent with pin_wo on creation and whenever access_key_wo_version changes.",
			MarkdownDescription: "Write-only SupportAssist access key: never stored in the Terraform plan or state (Terraform 1.11 or later). Sent with `pin_wo` on creation and whenever `access_key_wo_version` changes.",
			Optional:            true,
			Sensitive:           true,
			WriteOnly:           true,
			Validators: []validator.String{
				// OneFS rejects keys longer than 8 bytes (Dell access keys are 8 characters).
				stringvalidator.LengthBetween(1, 8),
				stringvalidator.AlsoRequires(path.MatchRoot("pin_wo")),
			},
		},
		"pin_wo": schema.StringAttribute{
			Description:         "Write-only SupportAssist pin: never stored in the Terraform plan or state (Terraform 1.11 or later).",
			MarkdownDescription: "Write-only SupportAssist pin: never stored in the Terraform plan or state (Terraform 1.11 or later).",
			Optional:            true,
			Sensitive:           true,
			WriteOnly:           true,
			Validators: []validator.String{
				stringvalidator.LengthAtLeast(1),
				stringvalidator.AlsoRequires(path.MatchRoot("access_key_wo")),
			},
		},
		"access_key_wo_version": schema.Int64Attribute{
			Description:         "Version of access_key_wo and pin_wo. Change it (for example increment it) to provision the cluster again.",
			MarkdownDescription: "Version of `access_key_wo` and `pin_wo`. Change it (for example increment it) to provision the cluster again.",
			Optional:            true,
		},
	}
}

// Create creates the resource and sets the initial Terraform state.
func (r *SupportAssistResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	tflog.Info(ctx, "Creating support assist resource state")
	var plan models.SupportAssistModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}

	accessKeyWO, wdiags := helper.WriteOnlyString(ctx, request.Config, path.Root("access_key_wo"), true)
	response.Diagnostics.Append(wdiags...)
	pinWO, wdiags := helper.WriteOnlyString(ctx, request.Config, path.Root("pin_wo"), true)
	response.Diagnostics.Append(wdiags...)
	if response.Diagnostics.HasError() {
		return
	}
	state, diags := helper.ManageSupportAssist(ctx, r.client, plan, accessKeyWO, pinWO)
	response.Diagnostics.Append(diags...)
	if diags.HasError() {
		return
	}

	// Save updated data into Terraform state
	response.Diagnostics.Append(response.State.Set(ctx, &state)...)
	tflog.Info(ctx, "Done with creating support assist resource state")
}

// Read refreshes the Terraform state with the latest value.
func (r *SupportAssistResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	tflog.Info(ctx, "Reading support assist resource state")
	var state models.SupportAssistModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	state, dig := helper.ReadSupportAssistDetails(ctx, r.client, state)
	response.Diagnostics.Append(dig...)

	// Save updated data into Terraform state
	response.Diagnostics.Append(response.State.Set(ctx, &state)...)
	tflog.Info(ctx, "Done with reading support assist resource state")

}

// Update updates the resource and sets the updated Terraform state.
func (r *SupportAssistResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	tflog.Info(ctx, "Updating support assist resource state")
	var plan models.SupportAssistModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}

	var state models.SupportAssistModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	var prior models.SupportAssistModel
	response.Diagnostics.Append(request.State.Get(ctx, &prior)...)
	if response.Diagnostics.HasError() {
		return
	}
	sendWO := !plan.AccessKeyWOVersion.Equal(prior.AccessKeyWOVersion)
	accessKeyWO, wdiags := helper.WriteOnlyString(ctx, request.Config, path.Root("access_key_wo"), sendWO)
	response.Diagnostics.Append(wdiags...)
	pinWO, wdiags := helper.WriteOnlyString(ctx, request.Config, path.Root("pin_wo"), sendWO)
	response.Diagnostics.Append(wdiags...)
	if response.Diagnostics.HasError() {
		return
	}
	state, diags := helper.ManageSupportAssist(ctx, r.client, plan, accessKeyWO, pinWO)
	response.Diagnostics.Append(diags...)
	if diags.HasError() {
		// Keep the prior state: the next plan reads the cluster and shows what is left to apply.
		return
	}

	// Save updated data into Terraform state
	response.Diagnostics.Append(response.State.Set(ctx, &state)...)
	tflog.Info(ctx, "Done with updating support assist resource state")
}

// Delete deletes the resource.
func (r SupportAssistResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	tflog.Info(ctx, "Deleting support assist resource state")
	var state models.SupportAssistModel

	// Read Terraform prior state data into the model
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)

	if response.Diagnostics.HasError() {
		return
	}

	response.State.RemoveResource(ctx)
	tflog.Info(ctx, "Done with deleting support assist resource state")
}

// ImportState imports the Terraform state into the Terraform resource.
func (r SupportAssistResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
}
