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
	powerscale "dell/powerscale-go-client"
	"fmt"
	"regexp"
	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/helper"
	"terraform-provider-powerscale/powerscale/models"
	"testing"

	. "github.com/bytedance/mockey"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func TestAccRoleResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: ProviderConfig + RoleResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_role.role_test", "name", roleName),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "description", roleDescription),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "members.#", "2"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "members.0.name", "admin"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.#", "1"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.0.name", "Support"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.0.permission", "r"),
				),
			},
			// ImportState testing
			{
				ResourceName: "powerscale_role.role_test",
				ImportState:  true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					assert.Equal(t, roleName, states[0].Attributes["name"])
					assert.Equal(t, roleDescription, states[0].Attributes["description"])
					return nil
				},
			},
			// Update
			{
				Config: ProviderConfig + RoleUpdatedResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_role.role_test", "name", roleName),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "description", roleDescription+"_modified"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "members.#", "1"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "members.0.name", "root"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.#", "2"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.0.name", "Shutdown"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.0.permission", "r"),
				),
			},
		},
	})
}

func TestAccRoleResourceErrorRead(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: ProviderConfig + RoleResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_role.role_test", "name", roleName),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "description", roleDescription),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "members.#", "2"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "members.0.name", "admin"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.#", "1"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.0.name", "Support"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.0.permission", "r"),
				),
			},
			// ImportState testing get none role
			{
				ResourceName: "powerscale_role.role_test",
				ImportState:  true,
				PreConfig: func() {
					FunctionMocker = Mock(helper.GetRole).Return(&powerscale.V14AuthRolesExtended{}, nil).Build()
				},
				ExpectError: regexp.MustCompile("not found"),
			},
			// ImportState testing get error
			{
				ResourceName: "powerscale_role.role_test",
				ImportState:  true,
				PreConfig: func() {
					FunctionMocker.Release()
					FunctionMocker = Mock(helper.GetRole).Return(nil, fmt.Errorf("mock error")).Build()
				},
				ExpectError: regexp.MustCompile("mock error"),
			},
			{
				ResourceName: "powerscale_role.role_test",
				ImportState:  true,
				PreConfig: func() {
					FunctionMocker.Release()
					FunctionMocker = Mock(helper.GetRole).Return(&powerscale.V14AuthRolesExtended{}, nil).Build().
						When(func(ctx context.Context, client *client.Client, roleModel models.RoleResourceModel) bool {
							return FunctionMocker.Times() == 2
						})
				},
				ExpectError: regexp.MustCompile("not found"),
			},
			{
				ResourceName: "powerscale_role.role_test",
				ImportState:  true,
				PreConfig: func() {
					FunctionMocker.Release()
					FunctionMocker = Mock(helper.GetRole).Return(nil, fmt.Errorf("mock error")).Build().
						When(func(ctx context.Context, client *client.Client, roleModel models.RoleResourceModel) bool {
							return FunctionMocker.Times() == 2
						})
				},
				ExpectError: regexp.MustCompile("mock error"),
			},
		},
	})
}

func TestAccRoleResourceMembersOnlyUpdate(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create role with members and privileges
			{
				Config: ProviderConfig + RoleResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_role.role_test", "name", roleName),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "members.#", "2"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.#", "1"),
				),
			},
			// Update only members, keeping privileges unchanged.
			// This verifies that the provider does NOT send unchanged
			// privileges in the update request (which would cause a 400
			// error for built-in roles).
			{
				Config: ProviderConfig + RoleMembersOnlyUpdateConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_role.role_test", "name", roleName),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "members.#", "1"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.#", "1"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.0.permission", "r"),
				),
			},
		},
	})
}

func TestAccRoleResourceSelectiveUpdateVerify(t *testing.T) {
	var capturedRoleToUpdate powerscale.V14AuthRoleExtendedExtended
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create role with members and privileges
			{
				Config: ProviderConfig + RoleResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_role.role_test", "name", roleName),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "members.#", "2"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.#", "1"),
				),
			},
			// Update only members, mock UpdateRole to capture the request and verify
			// that privileges are NOT included in the update struct.
			{
				Config: ProviderConfig + RoleMembersOnlyUpdateConfig,
				PreConfig: func() {
					FunctionMocker = Mock(helper.UpdateRole).To(func(ctx context.Context, client *client.Client, roleModel models.RoleResourceModel, roleToUpdate powerscale.V14AuthRoleExtendedExtended) error {
						capturedRoleToUpdate = roleToUpdate
						// Verify privileges are NOT sent when only members changed
						assert.Nil(t, roleToUpdate.Privileges, "privileges should not be sent when only members changed")
						assert.NotNil(t, roleToUpdate.Members, "members should be sent when members changed")
						return fmt.Errorf("mock update to verify selective fields")
					}).Build()
				},
				ExpectError: regexp.MustCompile("mock update to verify selective fields"),
			},
		},
	})
	_ = capturedRoleToUpdate
}

func TestAccRoleResourceErrorCreate(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      ProviderConfig + RoleInvalidResourceConfig,
				ExpectError: regexp.MustCompile(".*Bad Request*."),
			},
		},
	})
}

func TestAccRoleResourceErrorCopyField(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: ProviderConfig + RoleResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_role.role_test", "name", roleName),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "description", roleDescription),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "members.#", "2"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "members.0.name", "admin"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.#", "1"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.0.name", "Support"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.0.permission", "r"),
				),
			},
			{
				ResourceName: "powerscale_role.role_test",
				ImportState:  true,
				PreConfig: func() {
					FunctionMocker = Mock(helper.CopyFields).Return(fmt.Errorf("mock error")).Build()
				},
				Config:      ProviderConfig + RoleResourceConfig,
				ExpectError: regexp.MustCompile("mock error"),
			},
			{
				PreConfig: func() {
					FunctionMocker.Release()
					FunctionMocker = Mock(helper.CopyFields).Return(fmt.Errorf("mock error")).Build().
						When(func(ctx context.Context, source, destination interface{}) bool {
							return FunctionMocker.Times() == 2
						})
				},
				Config:      ProviderConfig + RoleUpdatedResourceConfig,
				ExpectError: regexp.MustCompile("mock error"),
			},
		},
	})
}

func TestAccRoleResourceErrorReadState(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				PreConfig: func() {
					FunctionMocker = Mock(helper.ReadFromState).Return(fmt.Errorf("mock error")).Build()
				},
				Config:      ProviderConfig + RoleResourceConfig,
				ExpectError: regexp.MustCompile("Could not read role param with error"),
			},
		},
	})
}

func TestAccRoleResourceReorderMemberError(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: ProviderConfig + RoleResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_role.role_test", "name", roleName),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "description", roleDescription),
				),
			},
			{
				PreConfig: func() {
					FunctionMocker = Mock(helper.ReorderRoleMembers).Return(types.List{}, fmt.Errorf("mock error")).Build()
				},
				Config:      ProviderConfig + RoleUpdatedResourceConfig,
				ExpectError: regexp.MustCompile("Could not reorder role members"),
			},
			{
				PreConfig: func() {
					FunctionMocker.Release()
					FunctionMocker = Mock(helper.ReorderRoleMembers).Return(types.List{}, fmt.Errorf("mock error")).Build().
						When(func(localMembers types.List, remoteMembers types.List) bool {
							return FunctionMocker.Times() == 2
						})
				},
				Config:      ProviderConfig + RoleUpdatedResourceConfig,
				ExpectError: regexp.MustCompile("Could not reorder role members"),
			},
		},
	})
}

func TestAccRoleResourceReorderPrivilegeError(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: ProviderConfig + RoleResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_role.role_test", "name", roleName),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "description", roleDescription),
				),
			},
			{
				PreConfig: func() {
					FunctionMocker = Mock(helper.ReorderRolePrivileges).Return(types.List{}, fmt.Errorf("mock error")).Build()
				},
				Config:      ProviderConfig + RoleUpdatedResourceConfig,
				ExpectError: regexp.MustCompile("Could not reorder role privileges"),
			},
			{
				PreConfig: func() {
					FunctionMocker.Release()
					FunctionMocker = Mock(helper.ReorderRolePrivileges).Return(types.List{}, fmt.Errorf("mock error")).Build().
						When(func(localMembers types.List, remoteMembers types.List) bool {
							return FunctionMocker.Times() == 2
						})
				},
				Config:      ProviderConfig + RoleUpdatedResourceConfig,
				ExpectError: regexp.MustCompile("Could not reorder role privileges"),
			},
		},
	})
}

func TestAccRoleResourceErrorUpdate(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: ProviderConfig + RoleResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_role.role_test", "name", roleName),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "description", roleDescription),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "members.#", "2"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "members.0.name", "admin"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.#", "1"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.0.name", "Support"),
					resource.TestCheckResourceAttr("powerscale_role.role_test", "privileges.0.permission", "r"),
				),
			},
			// Update param read error
			{
				Config: ProviderConfig + RoleUpdatedResourceConfig,
				PreConfig: func() {
					FunctionMocker = Mock(helper.ReadFromState).Return(fmt.Errorf("mock error")).Build()
				},
				ExpectError: regexp.MustCompile("Could not read role param with error"),
			},
			// Update get error
			{
				Config: ProviderConfig + RoleUpdatedResourceConfig,
				PreConfig: func() {
					FunctionMocker.Release()
					FunctionMocker = Mock(helper.UpdateRole).Return(fmt.Errorf("mock error")).Build()
				},
				ExpectError: regexp.MustCompile("mock error"),
			},
			// Update get none role
			{
				Config: ProviderConfig + RoleUpdatedResourceConfig,
				PreConfig: func() {
					FunctionMocker.Release()
					FunctionMocker = Mock(helper.GetRole).Return(&powerscale.V14AuthRolesExtended{}, nil).Build().
						When(func(ctx context.Context, client *client.Client, roleModel models.RoleResourceModel) bool {
							return FunctionMocker.Times() == 2
						})
				},
				ExpectError: regexp.MustCompile(".*Could not read updated role*."),
			},
			// Update get error
			{
				Config: ProviderConfig + RoleUpdatedResourceConfig2,
				PreConfig: func() {
					FunctionMocker.Release()
					FunctionMocker = Mock(helper.GetRole).Return(nil, fmt.Errorf("mock error")).Build().
						When(func(ctx context.Context, client *client.Client, roleModel models.RoleResourceModel) bool {
							return FunctionMocker.Times() == 2
						})
				},
				ExpectError: regexp.MustCompile("mock error"),
			},
			//Update Invalid Config
			{
				PreConfig: func() {
					FunctionMocker.Release()
				},
				Config:      ProviderConfig + RoleInvalidResourceConfig,
				ExpectError: regexp.MustCompile(".*Bad Request*."),
			},
		},
	})
}

var roleName = "role_at_test"
var roleDescription = "role_description"

var RoleResourceConfig = fmt.Sprintf(`
resource "powerscale_role" "role_test" {
	name = "%s"
	description = "%s"
	members = [
		{
			id = "UID:10"
		},
		{
			id = "UID:0"
		}
	]
	privileges = [
		{
			id = "ISI_PRIV_SYS_SUPPORT",
			permission = "r"
		}
	]
}
`, roleName, roleDescription)

var RoleInvalidResourceConfig = fmt.Sprintf(`
resource "powerscale_role" "role_test" {
	name = "%s"
	description = "%s"
	members = [
		{
			id = "UID:10"
		},
		{
			id = "UID:0"
		}
	]
	privileges = [
		{
			id = "INVALID_PRIVILEGE",
			permission = "r"
		}
	]
}
`, roleName, roleDescription)

var RoleUpdatedResourceConfig = fmt.Sprintf(`
resource "powerscale_role" "role_test" {
	name = "%s"
	description = "%s"
	members = [
		{
			id = "UID:0"
		}
	]
	privileges = [
		{
			id = "ISI_PRIV_SYS_SHUTDOWN",
			permission = "r"
		},
		{
			id = "ISI_PRIV_SYS_SUPPORT",
			permission = "r"
		}
	]
}
`, roleName, roleDescription+"_modified")

var RoleUpdatedResourceConfig2 = fmt.Sprintf(`
resource "powerscale_role" "role_test" {
	name = "%s"
	description = "%s"
	members = [
		{
			id = "UID:0"
		}
	]
	privileges = [
		{
			id = "ISI_PRIV_SYS_TIME",
			permission = "w"
		}
	]
}
`, roleName, roleDescription+"_modified")

// RoleMembersOnlyUpdateConfig changes only members while keeping privileges the same as RoleResourceConfig.
// This verifies that unchanged privileges are NOT sent to the API (fix for built-in role update issue).
var RoleMembersOnlyUpdateConfig = fmt.Sprintf(`
resource "powerscale_role" "role_test" {
	name = "%s"
	description = "%s"
	members = [
		{
			id = "UID:0"
		}
	]
	privileges = [
		{
			id = "ISI_PRIV_SYS_SUPPORT",
			permission = "r"
		}
	]
}
`, roleName, roleDescription)

// TestAccRoleResourceImportNoDrift checks that importing a role plans no change when the configuration leaves its
// Optional attributes out (the import must store null, not the empty values OneFS answers).
func TestAccRoleResourceImportNoDrift(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: importNoDriftSteps(ProviderConfig+`
resource "powerscale_role" "r" {
	name = "tfaccImportNoDrift"
}
`, "powerscale_role.r", importIDFromState("powerscale_role.r")),
	})
}
