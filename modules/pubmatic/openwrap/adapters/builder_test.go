package adapters

import (
	"testing"

	"github.com/prebid/prebid-server/v4/openrtb_ext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetBuilderTeqBlazeAliases(t *testing.T) {
	initBidderBuilderFactory()

	require.NoError(t, openrtb_ext.SetAliasBidderName("gravite", openrtb_ext.BidderTeqBlaze))
	require.NoError(t, openrtb_ext.SetAliasBidderName("pinkLion", openrtb_ext.BidderTeqBlaze))

	for _, alias := range []string{"gravite", "pinkLion"} {
		t.Run(alias, func(t *testing.T) {
			builder := GetBuilder(alias)
			assert.NotNil(t, builder)

			got, err := builder(BidderParameters{
				AdapterName: alias,
				FieldMap:    JSONObject{"placementId": "test-placement"},
			})
			require.NoError(t, err)
			AssertJSON(t, []byte(`{"placementId":"test-placement"}`), got)
		})
	}
}
