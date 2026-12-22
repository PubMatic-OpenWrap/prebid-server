package adapters

import (
	"testing"

	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/models"
	"github.com/prebid/prebid-server/v4/openrtb_ext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetBuilderTeqBlazeAliases(t *testing.T) {
	initBidderBuilderFactory()
	require.NoError(t, openrtb_ext.SetAliasBidderName(models.BidderGraviteAlias, openrtb_ext.BidderTeqBlaze))

	builder := GetBuilder(models.BidderGraviteAlias)
	assert.NotNil(t, builder)

	got, err := builder(BidderParameters{
		AdapterName: models.BidderGraviteAlias,
		FieldMap:    JSONObject{"placementId": "test-placement"},
	})
	require.NoError(t, err)
	AssertJSON(t, []byte(`{"placementId":"test-placement"}`), got)
}
