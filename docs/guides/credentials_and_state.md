---
# Copyright (c) 2026 Dell Inc. or its subsidiaries. All Rights Reserved.

# Licensed under the Mozilla Public License Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at

#     http://mozilla.org/MPL/2.0/


# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
page_title: "Managing Credentials and State"
title: "Managing Credentials and State"
linkTitle: "Managing Credentials and State"
---

# Managing Credentials and State

The provider needs a PowerScale user name and password, and several resources accept secrets of their own (for example S3 keys, SNMP v3 passwords and SyncIQ policy passwords). This guide shows how to keep those values out of your configuration files and how to protect the Terraform state that stores them.

## Do not hardcode credentials

Never write a password into a `.tf` or `.tfvars` file that is committed to source control. Supply credentials at run time instead:

* **Environment variables.** The provider reads `POWERSCALE_USERNAME`, `POWERSCALE_PASSWORD` and `POWERSCALE_ENDPOINT`. See [Environment Variables](../environment_variables.md).
* **Terraform variables marked `sensitive`.** Pass them with `TF_VAR_<name>` from your CI credential store.
* **A secrets manager**, such as HashiCorp Vault (example below).

## Reading provider credentials from HashiCorp Vault

This example reads the PowerScale credentials from a Vault KV version 2 secret at `secret/powerscale/cluster01`. The secret holds the keys `username` and `password`. The Vault provider authenticates with the `VAULT_ADDR` and `VAULT_TOKEN` environment variables (or any other Vault auth method), so no Vault token is written to the configuration.

The secret is read with an ephemeral resource (Terraform 1.10 or later, Vault provider 5.x), so the credentials are used to configure the provider but are never written to the plan or the state.

```terraform
terraform {
  required_providers {
    powerscale = {
      source = "registry.terraform.io/dell/powerscale"
    }
    vault = {
      source  = "hashicorp/vault"
      version = ">= 5.0"
    }
  }
}

variable "endpoint" {
  type        = string
  description = "PowerScale endpoint, for example https://cluster01.example.com:8080"
}

provider "vault" {}

ephemeral "vault_kv_secret_v2" "powerscale" {
  mount = "secret"
  name  = "powerscale/cluster01"
}

provider "powerscale" {
  endpoint = var.endpoint
  username = ephemeral.vault_kv_secret_v2.powerscale.data["username"]
  password = ephemeral.vault_kv_secret_v2.powerscale.data["password"]
  insecure = false
}
```

The provider `password` attribute is marked sensitive, so Terraform does not print it in plan or apply output. Keep `insecure = false` and make the cluster certificate trusted by the host that runs Terraform. Disable TLS verification only in an isolated lab.

## Protecting the Terraform state

Terraform stores resource attributes in its state, **including values marked sensitive**. A sensitive attribute is hidden in plan output, but it is still stored in clear text in the state file. Treat the state as a secret:

* Store the state in a remote backend that encrypts data at rest and supports locking, such as HCP Terraform / Terraform Enterprise, or an object-store backend with server-side encryption enabled.
* Restrict read access to the backend to the people and pipelines that run Terraform, and audit that access.
* Do not commit `terraform.tfstate`, `terraform.tfstate.backup` or plan files (`*.tfplan`) to source control.
* Avoid `terraform show -json` and `terraform output` in shared CI logs, because they print sensitive values from the state.

For example, an encrypted S3-compatible backend with locking:

```terraform
terraform {
  backend "s3" {
    bucket       = "example-terraform-state"
    key          = "powerscale/cluster01.tfstate"
    region       = "us-east-1"
    encrypt      = true
    use_lockfile = true
  }
}
```

Supply backend credentials through the backend's own environment variables or a credentials file, not in this block.
