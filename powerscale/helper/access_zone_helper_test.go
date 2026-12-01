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
	"context"
	"encoding/json"
	"testing"

	powerscale "dell/powerscale-go-client"

	"github.com/stretchr/testify/assert"
)

// System zones such as AvVendor are reported with zone IDs outside the int32
// range (0xFFFFFFFE). Listing zones must not fail when such a zone exists.
const zonesWithAvVendorResponse = `{
  "zones": [
    {"id": "System", "name": "System", "path": "/ifs", "zone_id": 1},
    {"id": "AvVendor", "name": "AvVendor", "path": "/ifs", "zone_id": 4294967294},
    {"id": "tfacc", "name": "tfacc", "path": "/ifs/tfacc", "zone_id": 2}
  ]
}`

func TestAccessZoneIDAboveInt32Range(t *testing.T) {
	var zones powerscale.V3Zones
	err := json.Unmarshal([]byte(zonesWithAvVendorResponse), &zones)
	assert.Nil(t, err)
	assert.Len(t, zones.Zones, 3)

	avVendor, err := GetSpecificZone(context.Background(), "AvVendor", zones.Zones)
	assert.Nil(t, err)
	assert.Equal(t, int64(4294967294), avVendor.ZoneID.ValueInt64())

	detail, err := AccessZoneDetailMapper(context.Background(), &zones.Zones[1])
	assert.Nil(t, err)
	assert.Equal(t, int64(4294967294), detail.ZoneID.ValueInt64())

	tfacc, err := GetSpecificZone(context.Background(), "tfacc", zones.Zones)
	assert.Nil(t, err)
	assert.Equal(t, int64(2), tfacc.ZoneID.ValueInt64())
}
