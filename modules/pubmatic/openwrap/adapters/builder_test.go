package adapters

import (
	"testing"

	"github.com/prebid/prebid-server/v4/openrtb_ext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetBuilderTeqBlazeAliases(t *testing.T) {
	const graviteBidder = "gravite"

	initBidderBuilderFactory()
	require.NoError(t, openrtb_ext.SetAliasBidderName(graviteBidder, openrtb_ext.BidderTeqBlaze))

	builder := GetBuilder(graviteBidder)
	assert.NotNil(t, builder)

	got, err := builder(BidderParameters{
		AdapterName: graviteBidder,
		FieldMap:    JSONObject{"placementId": "test-placement"},
	})
	require.NoError(t, err)
	AssertJSON(t, []byte(`{"placementId":"test-placement"}`), got)
}
