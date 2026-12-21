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

// singletonDestroyNote is appended to the description of every resource that manages a
// cluster-wide (or zone-wide) object OneFS cannot delete: destroying it only forgets it.
const singletonDestroyNote = " Destroying this resource only removes it from the Terraform state: what it manages stays on the cluster unchanged, as OneFS cannot delete it. To return to the factory values, set them explicitly and apply before destroying."

// supportAssistLifecycleNote documents what enabling Dell Technologies connectivity services
// changes on the cluster and what stays after disabling it (measured on OneFS 9.16).
const supportAssistLifecycleNote = " Enabling requires `accepted_terms = true` and at least one network pool; provisioning" +
	" (`access_key_wo`/`pin_wo`) additionally requires the service to be enabled and reaches Dell's back end." +
	" Disabling (`supportassist_enabled = false`, in the same apply as removing the network pools if wanted)" +
	" stops reporting to Dell; settings, terms and pools go back as configured. What stays after disabling:" +
	" the `SupportAssistRole` role created by OneFS at the first activation (member: the built-in `ese` account," +
	" privileges Platform API read and Remote Support write); contact `email`, `phone` and `language`, which" +
	" OneFS can never clear once set; and, per Dell's documentation, enabling permanently disables the legacy" +
	" Secure Remote Services (SRS)."
