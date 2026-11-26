package openwrap

import (
	"context"
	"net/http"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/prebid/prebid-server/v4/hooks/hookstage"
	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/config"
	mock_metrics "github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/metrics/mock"
	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/models"
	mock_feature "github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/publisherfeature/mock"
)

func benchmarkEntrypointPayload(path, query string, body []byte) hookstage.EntrypointPayload {
	r, err := http.NewRequest(http.MethodPost, "http://localhost"+path+"?"+query, nil)
	if err != nil {
		panic(err)
	}
	r.Header.Set("User-Agent", "bench-ua")
	r.Header.Set("SOURCE_IP", "127.0.0.1")
	return hookstage.EntrypointPayload{
		Request: r,
		Body:    body,
	}
}

func BenchmarkHandleEntrypointHook_V25(b *testing.B) {
	ctrl := gomock.NewController(b)
	defer ctrl.Finish()

	mockEngine := mock_metrics.NewMockMetricsEngine(ctrl)
	mockEngine.EXPECT().RecordEntrypointPhaseDuration(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockFeature := mock_feature.NewMockFeature(ctrl)

	m := OpenWrap{
		cfg: config.Config{
			Tracker: config.Tracker{Endpoint: "t.pubmatic.com", VideoErrorTrackerEndpoint: "t.pubmatic.com/error"},
		},
		metricEngine: mockEngine,
		pubFeatures:  mockFeature,
	}
	payload := benchmarkEntrypointPayload(
		"/openrtb/2.5",
		"sshb=2",
		[]byte(`{"id":"bench","imp":[{"id":"1","banner":{"w":300,"h":250},"tagid":"au1"}],"app":{"publisher":{"id":"5890"}},"ext":{"wrapper":{"profileid":5890,"versionid":1}}}`),
	)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = m.handleEntrypointHook(context.Background(), hookstage.ModuleInvocationContext{}, payload)
	}
}

func BenchmarkHandleEntrypointHook_AppLovinMax(b *testing.B) {
	ctrl := gomock.NewController(b)
	defer ctrl.Finish()

	mockEngine := mock_metrics.NewMockMetricsEngine(ctrl)
	mockEngine.EXPECT().RecordEntrypointPhaseDuration(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockEngine.EXPECT().RecordSignalDataStatus(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockFeature := mock_feature.NewMockFeature(ctrl)

	m := OpenWrap{
		cfg: config.Config{
			Tracker: config.Tracker{Endpoint: "t.pubmatic.com", VideoErrorTrackerEndpoint: "t.pubmatic.com/error"},
		},
		metricEngine: mockEngine,
		pubFeatures:  mockFeature,
	}

	signal := `{"id":"sig","imp":[{"id":"1","banner":{"w":300,"h":250},"displaymanager":"PubMatic_OpenBid_SDK"}],"app":{"publisher":{"id":"111"}},"ext":{"wrapper":{"profileid":58135,"versionid":1,"clientconfig":1}}}`
	body := []byte(`{"id":"bench","imp":[{"id":"1","banner":{"w":300,"h":250},"tagid":"/au"}],"app":{"publisher":{"id":"111"}},"user":{"data":[{"segment":[{"signal":` + quoteJSON(signal) + `}]}]},"ext":{"prebid":{"bidderparams":{"pubmatic":{"wrapper":{"profileid":222,"versionid":1}}}}}}`)

	payload := benchmarkEntrypointPayload(
		"/openrtb2/auction",
		"source=owsdk&"+models.Agent+"="+models.AppLovinMaxAgent,
		body,
	)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = m.handleEntrypointHook(context.Background(), hookstage.ModuleInvocationContext{}, payload)
	}
}

func BenchmarkExtractEntrypointBodyMeta(b *testing.B) {
	body := []byte(`{"ext":{"prebid":{"debug":true,"bidderparams":{"pubmatic":{"sendburl":true,"wrapper":{"profileid":222,"versionid":1}}}}}}`)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = extractEntrypointBodyMeta(body, models.EndpointAppLovinMax)
	}
}

func quoteJSON(s string) string {
	// Minimal JSON string quoting for benchmark fixtures.
	out := make([]byte, 0, len(s)+2)
	out = append(out, '"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\', '"':
			out = append(out, '\\', c)
		default:
			out = append(out, c)
		}
	}
	out = append(out, '"')
	return string(out)
}
