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

package provider

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"terraform-provider-powerscale/client"
	"terraform-provider-powerscale/powerscale/helper"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccSessionClient returns a PAPI client using session authentication, which every
// OneFS release accepts (basic authentication is disabled by default since OneFS 9.x).
func testAccSessionClient(t *testing.T) *client.Client {
	t.Helper()
	c, err := client.NewClient(powerscaleEndpoint, powerscaleInsecure, powerscaleUsername, powerscalePassword,
		client.SessionAuthType, 2000)
	if err != nil {
		t.Fatalf("cannot create PAPI client: %v", err)
	}
	return c
}

// TestAccNtpServerResourceDeletedOutsideTerraform checks that an object deleted outside Terraform
// is planned for creation again instead of failing the refresh with a 404 error.
func TestAccNtpServerResourceDeletedOutsideTerraform(t *testing.T) {
	name := "regression404.ntp.test"
	config := ProviderConfig + fmt.Sprintf(`
resource "powerscale_ntpserver" "gone" {
	name = "%s"
}
`, name)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() {
					if err := helper.DeleteNtpServer(context.Background(), testAccSessionClient(t), name); err != nil {
						t.Fatalf("cannot delete the NTP server outside Terraform: %v", err)
					}
				},
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("powerscale_ntpserver.gone", plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

// TestAccUserResourceRenameRejected checks that renaming a user is rejected (the apply fails before
// changing anything) and leaves the user untouched, and that destroying with the edited name works:
// OneFS cannot rename a user, and a replacement would be a new account (new SID/UID).
func TestAccUserResourceRenameRejected(t *testing.T) {
	config := func(name string) string {
		return ProviderConfig + fmt.Sprintf(`
resource "powerscale_user" "rename" {
	name     = "%s"
	password = "Tfacc-Passw0rd!"
}
`, name)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("tfaccUserRename")},
			{
				Config:      config("tfaccUserRenamed"),
				ExpectError: regexp.MustCompile(`OneFS cannot rename a user`),
			},
			{
				Config: config("tfaccUserRename"),
				Check:  resource.TestCheckResourceAttr("powerscale_user.rename", "name", "tfaccUserRename"),
			},
			// Destroying with the edited name must work: the change is only rejected at apply time.
			{
				Config:  config("tfaccUserRenamed"),
				Destroy: true,
			},
		},
	})
}

// TestAccUserGroupResourceRenameRejected is TestAccUserResourceRenameRejected for user groups.
func TestAccUserGroupResourceRenameRejected(t *testing.T) {
	config := func(name string) string {
		return ProviderConfig + fmt.Sprintf(`
resource "powerscale_user_group" "rename" {
	name = "%s"
}
`, name)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("tfaccGroupRename")},
			{
				Config:      config("tfaccGroupRenamed"),
				ExpectError: regexp.MustCompile(`OneFS cannot rename a group`),
			},
			{
				Config: config("tfaccGroupRename"),
				Check:  resource.TestCheckResourceAttr("powerscale_user_group.rename", "name", "tfaccGroupRename"),
			},
			// Destroying with the edited name must work: the change is only rejected at apply time.
			{
				Config:  config("tfaccGroupRenamed"),
				Destroy: true,
			},
		},
	})
}

// TestAccUserAndGroupResourceConfiguredSID checks that a user and a group can be created with a
// configured sid: the schema requires the "SID:" prefix, which OneFS refuses on creation.
func TestAccUserAndGroupResourceConfiguredSID(t *testing.T) {
	const userSID, groupSID = "SID:S-1-5-21-4077187308-910586671-2528345510-19981", "SID:S-1-5-21-4077187308-910586671-2528345510-19982"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: ProviderConfig + fmt.Sprintf(`
resource "powerscale_user" "sid" {
	name     = "tfaccUserSID"
	password = "Tfacc-Passw0rd!"
	sid      = "%s"
}
resource "powerscale_user_group" "sid" {
	name = "tfaccGroupSID"
	sid  = "%s"
}
`, userSID, groupSID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("powerscale_user.sid", "sid", userSID),
					resource.TestCheckResourceAttr("powerscale_user_group.sid", "sid", groupSID),
				),
			},
		},
	})
}

// importNoDriftSteps creates the resources of config, then imports res with an import block and the
// id returned by importID: the testing framework fails unless the import plans no change, i.e. the
// import stores what a configuration leaving the Optional attributes out does (null, not the empty
// values OneFS answers).
func importNoDriftSteps(config, res string, importID resource.ImportStateIdFunc) []resource.TestStep {
	return []resource.TestStep{
		{Config: config},
		{
			Config:            config,
			ResourceName:      res,
			ImportState:       true,
			ImportStateKind:   resource.ImportBlockWithID,
			ImportStateIdFunc: importID,
		},
	}
}

func importIDFromState(res string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		return s.RootModule().Resources[res].Primary.ID, nil
	}
}

// TestAccImportNoDrift checks that importing role, filesystem, filepool policy, SMB share and quota
// plans no change when the configuration leaves their Optional attributes out.
func TestAccImportNoDrift(t *testing.T) {
	const fs = `
resource "powerscale_filesystem" "fs" {
	directory_path = "/ifs/data"
	name           = "tfaccImportNoDrift"
	group = { id = "GID:0", name = "wheel", type = "group" }
	owner = { id = "UID:0", name = "root", type = "user" }
}
`
	cases := map[string]struct {
		config, res string
		id          resource.ImportStateIdFunc
	}{
		"role": {`
resource "powerscale_role" "r" {
	name = "tfaccImportNoDrift"
}
`, "powerscale_role.r", importIDFromState("powerscale_role.r")},
		"filesystem": {fs, "powerscale_filesystem.fs", importIDFromState("powerscale_filesystem.fs")},
		"filepool_policy": {`
resource "powerscale_filepool_policy" "fp" {
	name = "tfaccImportNoDrift"
	file_matching_pattern = {
		or_criteria = [{ and_criteria = [{ operator = "==", type = "name", value = "tfacc*" }] }]
	}
}
`, "powerscale_filepool_policy.fp", importIDFromState("powerscale_filepool_policy.fp")},
		"smb_share": {`
resource "powerscale_smb_share" "s" {
	name = "tfaccImportNoDrift"
	path = "/ifs/data"
	permissions = [{
		permission = "read", permission_type = "allow"
		trustee = { id = "SID:S-1-1-0", name = "Everyone", type = "wellknown" }
	}]
}
`, "powerscale_smb_share.s", importIDFromState("powerscale_smb_share.s")},
		"quota": {fs + `
resource "powerscale_quota" "q" {
	path              = "/ifs/data/tfaccImportNoDrift"
	type              = "directory"
	include_snapshots = false
	depends_on        = [powerscale_filesystem.fs]
}
`, "powerscale_quota.q", importIDFromState("powerscale_quota.q")},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { testAccPreCheck(t) },
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps:                    importNoDriftSteps(ProviderConfig+c.config, c.res, c.id),
			})
		})
	}
}
