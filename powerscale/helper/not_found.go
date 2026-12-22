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

package helper

import (
	"errors"
	"net/http"
	"strings"

	powerscale "dell/powerscale-go-client"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// notFoundStatus is the HTTP status line the PowerScale client uses as error text for a 404.
var notFoundStatus = "404 " + http.StatusText(http.StatusNotFound)

// IsNotFound reports whether err comes from a PowerScale API call answered with 404 Not Found.
//
// The generated client returns a GenericOpenAPIError whose text is the HTTP status line, and
// most helpers flatten it into a string (see GetErrorString) that still ends with that status
// line, so both forms are recognized.
func IsNotFound(err error) bool {
	if err == nil {
		return false
	}
	var apiErr *powerscale.GenericOpenAPIError
	if errors.As(err, &apiErr) {
		return apiErr.Error() == notFoundStatus
	}
	var apiErrValue powerscale.GenericOpenAPIError
	if errors.As(err, &apiErrValue) {
		return apiErrValue.Error() == notFoundStatus
	}
	return strings.Contains(err.Error(), notFoundStatus)
}

// IsNotFoundDiags reports whether diags hold an error built from a 404 Not Found API answer,
// for the helpers that return diagnostics instead of an error.
func IsNotFoundDiags(diags diag.Diagnostics) bool {
	for _, d := range diags.Errors() {
		if strings.Contains(d.Detail(), notFoundStatus) {
			return true
		}
	}
	return false
}
