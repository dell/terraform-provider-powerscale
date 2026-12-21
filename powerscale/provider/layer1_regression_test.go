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

// TestAccUserResourceRenameRejected checks that renaming a user fails at plan time and leaves the
// user untouched: OneFS cannot rename a user, and a replacement would be a new account (new SID/UID).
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
		},
	})
}
