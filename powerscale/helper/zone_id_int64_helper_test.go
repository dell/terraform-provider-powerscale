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
	"terraform-provider-powerscale/powerscale/models"

	"github.com/stretchr/testify/assert"
)

// avVendorZoneID is the zone ID OneFS reports for the built-in AvVendor zone (0xFFFFFFFE),
// which is outside the int32 range.
const avVendorZoneID = int64(4294967294)

func TestSmbShareZidAboveInt32Range(t *testing.T) {
	var shares powerscale.V7SmbSharesExtended
	err := json.Unmarshal([]byte(`{"shares": [{"id": "av", "name": "av", "path": "/ifs", "zid": 4294967294}]}`), &shares)
	assert.Nil(t, err)
	assert.Equal(t, avVendorZoneID, shares.Shares[0].Zid)

	var resourceState models.SmbShareResource
	err = CopyFieldsToNonNestedModel(context.Background(), shares.Shares[0], &resourceState)
	assert.Nil(t, err)
	assert.Equal(t, avVendorZoneID, resourceState.Zid.ValueInt64())

	var entity models.SmbShareDatasourceEntity
	err = CopyFields(context.Background(), shares.Shares[0], &entity)
	assert.Nil(t, err)
	assert.Equal(t, avVendorZoneID, entity.Zid.ValueInt64())

	for _, target := range []any{&powerscale.V1SmbShareExtended{}, &powerscale.V3SmbShareExtended{}, &powerscale.V6SmbShareExtended{}, &powerscale.V12SmbShareExtended{}} {
		assert.Nil(t, json.Unmarshal([]byte(`{"id": "av", "zid": 4294967294}`), target))
	}
}

func TestAuthAndMappingZidAboveInt32Range(t *testing.T) {
	const ntoken = `{"ntoken": {"zid": 4294967294, "zone": "AvVendor"}}`
	var v1Auth powerscale.V1AuthId
	assert.Nil(t, json.Unmarshal([]byte(ntoken), &v1Auth))
	assert.Equal(t, avVendorZoneID, v1Auth.Ntoken.GetZid())

	var v14Auth powerscale.V14AuthId
	assert.Nil(t, json.Unmarshal([]byte(ntoken), &v14Auth))
	assert.Equal(t, avVendorZoneID, v14Auth.Ntoken.GetZid())

	const mapping = `{"mapping": [{"zid": 4294967294, "zone": "AvVendor"}]}`
	var v1Lookup powerscale.V1MappingUsersLookup
	assert.Nil(t, json.Unmarshal([]byte(mapping), &v1Lookup))
	assert.Equal(t, avVendorZoneID, v1Lookup.Mapping[0].GetZid())

	var v16Lookup powerscale.V16MappingUsersLookup
	assert.Nil(t, json.Unmarshal([]byte(mapping), &v16Lookup))
	assert.Equal(t, avVendorZoneID, v16Lookup.Mapping[0].GetZid())

	var idResolutionZones powerscale.V7IdResolutionZones
	assert.Nil(t, json.Unmarshal([]byte(`{"zones": [{"id": "AvVendor", "zone_id": 4294967294}]}`), &idResolutionZones))
	assert.Equal(t, avVendorZoneID, idResolutionZones.Zones[0].GetZoneId())
}
