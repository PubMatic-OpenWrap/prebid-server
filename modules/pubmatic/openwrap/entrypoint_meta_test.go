package openwrap

import (
	"testing"

	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtractEntrypointBodyMeta(t *testing.T) {
	tests := []struct {
		name       string
		body       []byte
		endpoint   string
		wantErr    bool
		wantProfID int
		wantDebug  bool
		wantBurl   bool
	}{
		{
			name:       "default_wrapper_path",
			body:       []byte(`{"ext":{"prebid":{"debug":true,"bidderparams":{"pubmatic":{"sendburl":true,"wrapper":{"profileid":222,"versionid":1}}}}}}`),
			endpoint:   models.EndpointAppLovinMax,
			wantProfID: 222,
			wantDebug:  true,
			wantBurl:   true,
		},
		{
			name:       "v25_wrapper_path",
			body:       []byte(`{"ext":{"wrapper":{"profileid":5890,"versionid":2},"prebid":{"debug":false}}}`),
			endpoint:   models.EndpointV25,
			wantProfID: 5890,
			wantDebug:  false,
			wantBurl:   false,
		},
		{
			name:     "missing_wrapper",
			body:     []byte(`{"id":"r1"}`),
			endpoint: models.EndpointV25,
			wantErr:  true,
		},
		{
			name:       "sdk_bidding_forces_sendburl",
			body:       []byte(`{"ext":{"prebid":{"bidderparams":{"pubmatic":{"sendburl":false,"wrapper":{"profileid":100}}}}}}`),
			endpoint:   models.EndpointAPS,
			wantProfID: 100,
			wantBurl:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extractEntrypointBodyMeta(tt.body, tt.endpoint)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantProfID, got.Wrapper.ProfileId)
			assert.Equal(t, tt.wantDebug, got.Debug)
			assert.Equal(t, tt.wantBurl, got.SendBurl)
		})
	}
}
