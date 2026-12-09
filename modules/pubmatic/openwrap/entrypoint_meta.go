package openwrap

import (
	"encoding/json"
	"fmt"

	"github.com/buger/jsonparser"
	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/models"
	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/sdk/sdkutils"
)

// entrypointBodyMeta holds fields extracted from the bid request body in a single
// jsonparser.EachKey pass after SDK/APS body mutations are complete.
type entrypointBodyMeta struct {
	Wrapper  models.RequestExtWrapper
	Debug    bool
	SendBurl bool
}

// wrapperPathsForEndpoint returns the jsonparser path for request wrapper based on endpoint.
func wrapperPathsForEndpoint(endpoint string) []string {
	if endpoint == models.EndpointV25 {
		return []string{"ext", "wrapper"}
	}
	return []string{"ext", "prebid", "bidderparams", "pubmatic", "wrapper"}
}

// extractEntrypointBodyMeta reads wrapper, debug, and sendburl from the request body
// in one jsonparser.EachKey walk. Used for SDK endpoints (v25 + SDK bidding).
func extractEntrypointBodyMeta(body []byte, endpoint string) (entrypointBodyMeta, error) {
	meta := entrypointBodyMeta{
		Wrapper: models.RequestExtWrapper{SSAuctionFlag: -1},
	}

	wrapperPath := wrapperPathsForEndpoint(endpoint)
	paths := [][]string{
		wrapperPath,
		{"ext", "prebid", "debug"},
		{"ext", "prebid", "bidderparams", "pubmatic", "sendburl"},
	}

	var (
		wrapperBytes []byte
		wrapperFound bool
		wrapperErr   error
	)

	jsonparser.EachKey(body, func(idx int, value []byte, dataType jsonparser.ValueType, keyErr error) {
		if keyErr != nil {
			return
		}
		switch idx {
		case 0: // wrapper
			if dataType == jsonparser.NotExist || dataType == jsonparser.Null {
				return
			}
			wrapperFound = true
			// value aliases body; safe until Unmarshal below while body is immutable.
			wrapperBytes = value
		case 1: // debug
			if dataType == jsonparser.Boolean {
				meta.Debug = string(value) == "true"
			}
		case 2: // sendburl
			if dataType == jsonparser.Boolean {
				meta.SendBurl = string(value) == "true"
			}
		}
	}, paths...)

	if !wrapperFound {
		return meta, fmt.Errorf("request.ext.wrapper not found")
	}
	if err := json.Unmarshal(wrapperBytes, &meta.Wrapper); err != nil {
		wrapperErr = fmt.Errorf("failed to decode request.ext.wrapper : %v", err)
		return meta, wrapperErr
	}

	if sdkutils.IsSdkBiddingEndpoint(endpoint) {
		meta.SendBurl = true
	}

	return meta, nil
}
