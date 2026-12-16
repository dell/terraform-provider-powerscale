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

# Available actions: Create, Update, Delete and Import.
# After `terraform apply` of this example file it will create a new user with the name set in `name` attribute on the PowerScale.

# PowerScale User allows you to authenticate through a local authentication provider. Remote users are restricted to read-only operations.
resource "powerscale_user" "testUser" {
  # Required name for creating. It cannot be changed afterwards: OneFS cannot rename a user, so a new
  # name fails the plan. To use another name, delete this resource and create a new one.
  name = "testUserResourceSample"

  # Optional query_force. If true, skip validation checks when creating user. The force option is required for user ID changes.
  # query_force = false

  # Optional query_zone, will return user according to zone. Specifies the zone that the user will belong to when creating. Once user is created, its zone cannot be changed.
  # query_zone = "testZone"

  # Optional query_provider, will return user according to provider. Specifies the provider that the user will belong to when creating. Once user is created, its provider cannot be changed.
  # query_provider = "testProvider"

  # Optional parameters when creating
  # sid = "SID:XXXX"

  # Optional parameters when creating and updating. 
  # uid      = 11000
  # roles    = ["SystemAdmin"]
  # enabled defaults to false (unlike OneFS): an active account says so explicitly.
  # enabled = true
  # unlock = false
  # email = "testTerraform@dell.com"
  # home_directory = "/ifs/home/testUserResourceSample"
  # password_expires = true
  # primary_group = "testPrimaryGroup"
  # prompt_password_change = false
  # shell = "/bin/zsh"
  # expiry = 123456
  # gecos = "testFullName"
}

# Password: by default Terraform does not manage it (leave password_wo out).
# To let Terraform set and rotate it, use the write-only argument (Terraform 1.11 or later):
# the value is never stored in the plan or the state. Bump password_wo_version to send it again.
# The deprecated `password` argument stores the secret in clear in the state: avoid it.
resource "powerscale_user" "withPassword" {
  name                = "testUserWithPassword"
  enabled             = true
  password_wo         = var.user_password
  password_wo_version = 1
}

variable "user_password" {
  type      = string
  sensitive = true
  ephemeral = true
}

# With a secret manager, read the password through an ephemeral resource (Terraform 1.10 or
# later) so that it never lands in the plan or the state either, e.g. HashiCorp Vault:
#
# ephemeral "vault_kv_secret_v2" "svc" {
#   mount = "secret"
#   name  = "powerscale/svc-backup"
# }
#
# resource "powerscale_user" "svcBackup" {
#   name                = "svc-backup"
#   enabled             = true
#   password_wo         = ephemeral.vault_kv_secret_v2.svc.data["password"]
#   password_wo_version = 3 # increment when the secret changes in Vault
# }

# After the execution of above resource block, user would have been created on the PowerScale array. 
# For more information, Please check the terraform state file. 