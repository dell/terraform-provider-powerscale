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
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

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

// testAccCanLogin reports whether user/password open a PAPI session on the cluster.
func testAccCanLogin(t *testing.T, user, password string) bool {
	t.Helper()
	body, _ := json.Marshal(map[string]interface{}{"username": user, "password": password, "services": []string{"platform"}})
	httpClient := &http.Client{
		Timeout:   30 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}, // #nosec G402 -- lab cluster with a self-signed certificate
	}
	resp, err := httpClient.Post(strings.TrimRight(powerscaleEndpoint, "/")+"/session/1/session", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("session request failed: %v", err)
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusCreated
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

// TestAccUserResourcePasswordWriteOnly checks the write-only password: it is never stored in the
// state, it is sent on creation, and it is sent again only when password_wo_version changes.
func TestAccUserResourcePasswordWriteOnly(t *testing.T) {
	const user = "tfaccwouser"
	config := func(password string, version int) string {
		return ProviderConfig + fmt.Sprintf(`
resource "powerscale_user" "wo" {
	name                = "%s"
	enabled             = true
	roles               = ["SystemAdmin"]
	password_wo         = "%s"
	password_wo_version = %d
}
`, user, password, version)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("WoFirst-Pass-4821", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("powerscale_user.wo", "password_wo"),
					resource.TestCheckResourceAttr("powerscale_user.wo", "password_wo_version", "1"),
					func(_ *terraform.State) error {
						if !testAccCanLogin(t, user, "WoFirst-Pass-4821") {
							return fmt.Errorf("the write-only password was not set on creation")
						}
						return nil
					},
				),
			},
			// A new value with the same version is not sent.
			{
				Config: config("WoIgnored-Pass-1188", 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			// Bumping the version sends the new value.
			{
				Config: config("WoSecond-Pass-7342", 2),
				Check: func(_ *terraform.State) error {
					if !testAccCanLogin(t, user, "WoSecond-Pass-7342") {
						return fmt.Errorf("the new write-only password was not sent")
					}
					if testAccCanLogin(t, user, "WoFirst-Pass-4821") {
						return fmt.Errorf("the old password still works")
					}
					return nil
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
