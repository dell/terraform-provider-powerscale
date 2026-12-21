---
# Copyright (c) 2024-2026 Dell Inc., or its subsidiaries. All Rights Reserved.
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

title: "powerscale_support_assist resource"
linkTitle: "powerscale_support_assist"
page_title: "powerscale_support_assist Resource - terraform-provider-powerscale"
subcategory: ""
description: |-
  This resource is used to manage the Support Assist settings of PowerScale Array. We can Create, Update and Delete the Support Assist settings using this resource. Note that, Support Assist settings is the native functionality of PowerScale. Destroying this resource only removes it from the Terraform state: what it manages stays on the cluster unchanged, as OneFS cannot delete it. To return to the factory values, set them explicitly and apply before destroying. Enabling requires accepted_terms = true and at least one network pool; provisioning (access_key_wo/pin_wo) additionally requires the service to be enabled and reaches Dell's back end. Disabling (supportassist_enabled = false, in the same apply as removing the network pools if wanted) stops reporting to Dell; settings, terms and pools go back as configured. What stays after disabling: the SupportAssistRole role created by OneFS at the first activation (member: the built-in ese account, privileges Platform API read and Remote Support write); contact email, phone and language, which OneFS can never clear once set; and, per Dell's documentation, enabling permanently disables the legacy Secure Remote Services (SRS).
---

# powerscale_support_assist (Resource)

This resource is used to manage the Support Assist settings of PowerScale Array. We can Create, Update and Delete the Support Assist settings using this resource. Note that, Support Assist settings is the native functionality of PowerScale. Destroying this resource only removes it from the Terraform state: what it manages stays on the cluster unchanged, as OneFS cannot delete it. To return to the factory values, set them explicitly and apply before destroying. Enabling requires `accepted_terms = true` and at least one network pool; provisioning (`access_key_wo`/`pin_wo`) additionally requires the service to be enabled and reaches Dell's back end. Disabling (`supportassist_enabled = false`, in the same apply as removing the network pools if wanted) stops reporting to Dell; settings, terms and pools go back as configured. What stays after disabling: the `SupportAssistRole` role created by OneFS at the first activation (member: the built-in `ese` account, privileges Platform API read and Remote Support write); contact `email`, `phone` and `language`, which OneFS can never clear once set; and, per Dell's documentation, enabling permanently disables the legacy Secure Remote Services (SRS).


## Example Usage

```terraform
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

# Available actions: Create, Read, Update, Delete and Import. Delete will clear the the state file.
# After `terraform apply` of this example file will update the settings according to the attributes set in the config.
# All attributes are optional. This resource expects atleast one attribute to be present in the config.

resource "powerscale_support_assist" "test" {
  supportassist_enabled   = true
  enable_download         = true
  automatic_case_creation = false
  enable_remote_support   = true
  accepted_terms          = true
  access_key              = "key"
  pin                     = "pin"
  telemetry = {
    offline_collection_period = 7200,
    telemetry_enabled         = true,
    telemetry_persist         = true,
    telemetry_threads         = 6
  }
  contact = {
    primary = {
      email      = "abc@gmail.com",
      first_name = "terraform_first",
      language   = "En",
      last_name  = "terraform_last",
      phone      = "1234567890"
    },
    secondary = {
      email      = "xyz@gmail.com",
      first_name = "terraform_second",
      language   = "No",
      last_name  = "terraform",
      phone      = "1234567890"
    }
  }
  connections = {
    mode = "gateway"
    gateway_endpoints = [
      {
        enabled      = true,
        host         = "1.2.3.4",
        port         = 9443,
        priority     = 1,
        use_proxy    = true,
        validate_ssl = true
      },
    ],
    network_pools = ["subnet0:pool0"]
  }
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Optional

- `accepted_terms` (Boolean) Set T&C accepted or rejected status
- `access_key` (String, Sensitive, Deprecated) SupportAssist access key
- `access_key_wo` (String, Sensitive) Write-only SupportAssist access key: never stored in the Terraform plan or state (Terraform 1.11 or later). Sent with `pin_wo` on creation and whenever `access_key_wo_version` changes.
- `access_key_wo_version` (Number) Version of `access_key_wo` and `pin_wo`. Change it (for example increment it) to provision the cluster again.
- `automatic_case_creation` (Boolean) True indicates automatic case creation is enabled
- `connections` (Attributes) (see [below for nested schema](#nestedatt--connections))
- `contact` (Attributes) (see [below for nested schema](#nestedatt--contact))
- `enable_download` (Boolean) True indicates downloads are enabled
- `enable_remote_support` (Boolean) Allow remote support.
- `pin` (String, Sensitive, Deprecated) SupportAssist pin
- `pin_wo` (String, Sensitive) Write-only SupportAssist pin: never stored in the Terraform plan or state (Terraform 1.11 or later).
- `supportassist_enabled` (Boolean) Whether SupportAssist is enabled
- `telemetry` (Attributes) (see [below for nested schema](#nestedatt--telemetry))

### Read-Only

- `id` (String) Placeholder ID

<a id="nestedatt--connections"></a>
### Nested Schema for `connections`

Optional:

- `gateway_endpoints` (Attributes List) Gateway details (see [below for nested schema](#nestedatt--connections--gateway_endpoints))
- `mode` (String) Connection Mode for SupportAssist: can be direct or via gateway
- `network_pools` (List of String) Network pools for gateway use

<a id="nestedatt--connections--gateway_endpoints"></a>
### Nested Schema for `connections.gateway_endpoints`

Optional:

- `enabled` (Boolean) Whether this gateway is enabled/disabled
- `host` (String) Gateway hostname or IPv4 address
- `port` (Number) Gateway port
- `priority` (Number) Gateway's priority
- `use_proxy` (Boolean) Whether to use Proxy for this gateway
- `validate_ssl` (Boolean) Whether to validate SSL for this gateway



<a id="nestedatt--contact"></a>
### Nested Schema for `contact`

Optional:

- `primary` (Attributes) (see [below for nested schema](#nestedatt--contact--primary))
- `secondary` (Attributes) (see [below for nested schema](#nestedatt--contact--secondary))

<a id="nestedatt--contact--primary"></a>
### Nested Schema for `contact.primary`

Optional:

- `email` (String) Contact's email address.
- `first_name` (String) Contact's first name.
- `language` (String)
- `last_name` (String) Contact's last name.
- `phone` (String) Contact's phone number.


<a id="nestedatt--contact--secondary"></a>
### Nested Schema for `contact.secondary`

Optional:

- `email` (String) Contact's email address.
- `first_name` (String) Contact's first name.
- `language` (String)
- `last_name` (String) Contact's last name.
- `phone` (String) Contact's phone number.



<a id="nestedatt--telemetry"></a>
### Nested Schema for `telemetry`

Optional:

- `offline_collection_period` (Number) Change the offline collection period for when the connection to gateway is down
- `telemetry_enabled` (Boolean) Change the status of telemetry
- `telemetry_persist` (Boolean) Change if files are kept after upload
- `telemetry_threads` (Number) Change the number of threads for telemetry gathers

Unless specified otherwise, all fields of this resource can be updated.

## Import

Import is supported using the following syntax:

```shell
# Copyright (c) 2024 Dell Inc., or its subsidiaries. All Rights Reserved.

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
# terraform import powerscale_support_assist.example_support_assist <anyString>
# Example:
terraform import powerscale_support_assist.example_support_assist "support_assist"
# After running this command, populate one or more fields in the config file to start managing this resource.
# Note: running "terraform show" after importing shows the current config/state of the resource. You can copy/paste that config to make it easier to manage the resource.
```