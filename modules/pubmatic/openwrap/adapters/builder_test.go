package adapters

import (
	"testing"

	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetBuilderGravite(t *testing.T) {
	initBidderBuilderFactory()

	builder := GetBuilder(models.BidderGravite)
	assert.NotNil(t, builder)

	got, err := builder(BidderParameters{
		AdapterName: models.BidderGravite,
		FieldMap:    JSONObject{"placementId": "test-placement"},
	})
	require.NoError(t, err)
	AssertJSON(t, []byte(`{"placementId":"test-placement"}`), got)
}