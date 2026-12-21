/*
Copyright (c) 2026 Dell Inc. or its subsidiaries. All Rights Reserved.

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

package helper

import (
	"errors"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/stretchr/testify/assert"
)

func TestIsNotFound(t *testing.T) {
	assert.False(t, IsNotFound(nil))
	assert.True(t, IsNotFound(errors.New("404 Not Found")))
	assert.True(t, IsNotFound(fmt.Errorf("error getting user - USER:x : Could not read user with error: User not found.  404 Not Found")))
	assert.False(t, IsNotFound(errors.New("409 Conflict")))
}

func TestIsNotFoundDiags(t *testing.T) {
	var diags diag.Diagnostics
	assert.False(t, IsNotFoundDiags(diags))

	diags.AddWarning("warning", "404 Not Found")
	assert.False(t, IsNotFoundDiags(diags), "only errors count")

	diags.AddError("Error reading storagepool tier", "Could not read storagepool tier with error: Tier not found.  500 Internal Server Error")
	assert.False(t, IsNotFoundDiags(diags))

	diags.AddError("Error reading nfs alias", "Could not read nfs alias with error: Alias not found.  404 Not Found")
	assert.True(t, IsNotFoundDiags(diags))
}
