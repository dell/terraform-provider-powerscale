---
# Copyright (c) 2023-2026 Dell Inc., or its subsidiaries. All Rights Reserved.
#
# Licensed under the Mozilla Public License Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://mozilla.org/MPL/2.0/
#
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

title: "powerscale_user resource"
linkTitle: "powerscale_user"
page_title: "powerscale_user Resource - terraform-provider-powerscale"
subcategory: ""
description: |-
  This resource is used to manage the User entity of PowerScale Array. We can Create, Update and Delete the User using this resource. We can also import an existing User from PowerScale array. PowerScale User allows you to authenticate through a local authentication provider. Remote users are restricted to read-only operations. Renaming is not supported: OneFS cannot rename a user. Changing name fails the plan; to use another name, delete this resource and create a new powerscale_user with the required configuration. The new user gets a new SID and UID unless they are set, so its files, ACLs, group memberships and roles do not carry over.
---

# powerscale_user (Resource)

This resource is used to manage the User entity of PowerScale Array. We can Create, Update and Delete the User using this resource. We can also import an existing User from PowerScale array. PowerScale User allows you to authenticate through a local authentication provider. Remote users are restricted to read-only operations. Renaming is not supported: OneFS cannot rename a user. Changing name fails the plan; to use another name, delete this resource and create a new powerscale_user with the required configuration. The new user gets a new SID and UID unless they are set, so its files, ACLs, group memberships and roles do not carry over.


## Example Usage

```terraform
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
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `name` (String) Specifies a user name. Cannot be updated: changing it fails the plan, as OneFS cannot rename a user. To use another name, delete this resource and create a new user.

### Optional

- `domain` (String) Specifies the domain that the object is part of. Cannot be updated.
- `email` (String) Specifies an email address.
- `enabled` (Boolean) If true, the authenticated user is enabled. Defaults to `false`, unlike OneFS (which enables new users): an active account must say so with `enabled = true`.
- `expiry` (Number) Specifies the Unix Epoch time at which the authenticated user will expire.
- `gecos` (String) Specifies the GECOS value, which is usually the full name.
- `home_directory` (String) Specifies a home directory for the user.
- `password` (String, Sensitive, Deprecated) Sets or Changes the password for the user. Deprecated: the value is stored in clear in the Terraform state, use `password_wo` and `password_wo_version` instead.
- `password_expires` (Boolean) If true, the password is allowed to expire.
- `password_wo` (String, Sensitive) Write-only password for the user: never stored in the Terraform plan or state (Terraform 1.11 or later). It is sent to the cluster on creation and whenever `password_wo_version` changes.
- `password_wo_version` (Number) Version of `password_wo`. Change it (for example increment it) to send a new `password_wo` to the cluster.
- `primary_group` (String) Specifies the name of the primary group.
- `prompt_password_change` (Boolean) If true, Prompts the user to change their password at the next login.
- `query_force` (Boolean) If true, skip validation checks when creating user. Need to be true, when changing user UID.
- `query_provider` (String) Specifies the provider type. Cannot be updated.
- `query_zone` (String) Specifies the zone that the object belongs to. Cannot be updated.
- `roles` (List of String) List of roles, the user is assigned.
- `shell` (String) Specifies a path to the shell for the user.
- `sid` (String) Specifies a security identifier. Cannot be updated.
- `uid` (Number) Specifies a numeric user identifier.
- `unlock` (Boolean) If true, the user account should be unlocked.

### Read-Only

- `dn` (String) Specifies a principal name for the user.
- `dns_domain` (String) Specifies the DNS domain.
- `expired` (Boolean) If true, the authenticated user has expired.
- `generated_gid` (Boolean) If true, the GID was generated.
- `generated_uid` (Boolean) If true, the UID was generated.
- `generated_upn` (Boolean) If true, the UPN was generated.
- `gid` (Object) Specifies a group identifier. (see [below for nested schema](#nestedatt--gid))
- `id` (String) Specifies the user ID.
- `locked` (Boolean) If true, indicates that the account is locked.
- `max_password_age` (Number) Specifies the maximum time in seconds allowed before the password expires.
- `password_expired` (Boolean) If true, the password has expired.
- `password_expiry` (Number) Specifies the time in Unix Epoch seconds that the password will expire.
- `password_last_set` (Number) Specifies the last time the password was set.
- `primary_group_sid` (Object) Specifies the persona of the primary group. (see [below for nested schema](#nestedatt--primary_group_sid))
- `provider_name` (String) Specifies the authentication provider that the object belongs to.
- `sam_account_name` (String) Specifies a user name.
- `type` (String) Specifies the object type.
- `upn` (String) Specifies a principal name for the user.
- `user_can_change_password` (Boolean) Specifies whether the password for the user can be changed.

<a id="nestedatt--gid"></a>
### Nested Schema for `gid`

Read-Only:

- `id` (String)
- `name` (String)
- `type` (String)


<a id="nestedatt--primary_group_sid"></a>
### Nested Schema for `primary_group_sid`

Read-Only:

- `id` (String)
- `name` (String)
- `type` (String)

Unless specified otherwise, all fields of this resource can be updated.

## Import

Import is supported using the following syntax:

```shell
# Copyright (c) 2023-2024 Dell Inc., or its subsidiaries. All Rights Reserved.

# Licensed under the Mozilla Public License Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at

#     http://mozilla.org/MPL/2.0/


# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# The command is
# terraform import powerscale_user.testUser [<zoneID>:]<userName>
# Example1, <zoneID> is Optional, defaults to System:
terraform import powerscale_user.testUser userName
# Example2:
terraform import powerscale_user.testUser zoneID:userName
# after running this command, populate the name field and other required parameters in the config file to start managing this resource.
# OneFS never returns passwords: an import leaves the password unmanaged. Keep password_wo out of
# the configuration to leave the current password alone. If password_wo is set, the first apply
# after the import sends it (password_wo_version cannot be imported), replacing the current one.
# Note: running "terraform show" after importing shows the current config/state of the resource. You can copy/paste that config to make it easier to manage the resource.
```