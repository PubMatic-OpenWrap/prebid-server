package openwrap

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/buger/jsonparser"
	"github.com/golang/mock/gomock"
	jsoniter "github.com/json-iterator/go"
	"github.com/prebid/openrtb/v20/openrtb2"
	mock_cache "github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/cache/mock"
	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/models"
)

func makeLargeORTBBody(targetSize int) []byte {
	filler := strings.Repeat("x", 80)
	padLen := targetSize - 2500
	if padLen < 100 {
		padLen = 100
	}
	pad := strings.Repeat("A", padLen)

	imps := make([]string, 0, 8)
	for i := 0; i < 8; i++ {
		imps = append(imps, `{"id":"i`+strconv.Itoa(i)+`","tagid":"3fa85f64-5717-4562-b3fc-2c963f66afa6","banner":{"w":300,"h":250,"format":[{"w":300,"h":250},{"w":728,"h":90}]},"ext":{"data":{"pbadslot":"/`+filler+`"}}}`)
	}

	body := `{"id":"r1","imp":[` + strings.Join(imps, ",") + `],"app":{"id":"app1","name":"DemoApp","bundle":"com.demo.app","publisher":{"id":"5890"},"content":{"title":"` + filler + `"}},"device":{"ua":"Mozilla/5.0","ip":"1.2.3.4","ifa":"aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee","make":"Apple","model":"iPhone","os":"iOS","h":2532,"w":1170,"geo":{"lat":37.77,"lon":-122.42,"country":"USA"},"ext":{"ifv":"` + filler + `"}},"user":{"id":"u1","buyeruid":"` + pad + `"},"ext":{"prebid":{"debug":true,"bidderparams":{"pubmatic":{"sendburl":true,"wrapper":{"profileid":222,"versionid":1,"ssauction":0,"clientconfig":1}}}}}}`
	return []byte(body)
}

var (
	body10kSDK = makeLargeORTBBody(10_000)
	body50kSDK = makeLargeORTBBody(50_000)
)

func extractBodyMetaOld(body []byte, endpoint string) (entrypointBodyMeta, error) {
	meta := entrypointBodyMeta{Wrapper: models.RequestExtWrapper{SSAuctionFlag: -1}}
	wrapperPath := wrapperPathsForEndpoint(endpoint)
	wb, _, _, err := jsonparser.Get(body, wrapperPath...)
	if err != nil {
		return meta, err
	}
	if err := json.Unmarshal(wb, &meta.Wrapper); err != nil {
		return meta, err
	}
	meta.Debug, _ = jsonparser.GetBoolean(body, "ext", "prebid", "debug")
	meta.SendBurl, _ = jsonparser.GetBoolean(body, "ext", "prebid", "bidderparams", "pubmatic", "sendburl")
	if endpoint == models.EndpointAppLovinMax || endpoint == models.EndpointAPS ||
		endpoint == models.EndpointGoogleSDK || endpoint == models.EndpointUnityLevelPlay ||
		endpoint == models.EndpointCloudX {
		meta.SendBurl = true
	}
	return meta, nil
}

func BenchmarkPhase1_BodyMeta_10k_Old(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(body10kSDK)))
	for i := 0; i < b.N; i++ {
		if _, err := extractBodyMetaOld(body10kSDK, models.EndpointAppLovinMax); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPhase1_BodyMeta_10k_New(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(body10kSDK)))
	for i := 0; i < b.N; i++ {
		if _, err := extractEntrypointBodyMeta(body10kSDK, models.EndpointAppLovinMax); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPhase1_BodyMeta_50k_Old(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(body50kSDK)))
	for i := 0; i < b.N; i++ {
		if _, err := extractBodyMetaOld(body50kSDK, models.EndpointAppLovinMax); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPhase1_BodyMeta_50k_New(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(body50kSDK)))
	for i := 0; i < b.N; i++ {
		if _, err := extractEntrypointBodyMeta(body50kSDK, models.EndpointAppLovinMax); err != nil {
			b.Fatal(err)
		}
	}
}

func makeAppLovinBody(targetSize int) []byte {
	signal := `{"id":"sig","imp":[{"id":"1","banner":{"w":300,"h":250,"format":[{"w":300,"h":250}]},"displaymanager":"PubMatic_OpenBid_SDK","displaymanagerver":"1.4.0"}],"app":{"publisher":{"id":"111"},"name":"OpenWrapperSample","bundle":"com.pubmatic.openbid.app"},"device":{"ua":"signal_UA","ip":"1.2.3.4","ifa":"07c387f2-e030-428f-8336-42f682150759","make":"Google","model":"Pixel","os":"Android","osv":"14","h":1794,"w":1080},"ext":{"wrapper":{"profileid":58135,"versionid":1,"clientconfig":1}}}`
	padLen := targetSize - len(signal) - 500
	if padLen < 100 {
		padLen = 100
	}
	pad := strings.Repeat("P", padLen)
	body := `{"id":"bench","imp":[{"id":"1","banner":{"w":300,"h":250},"tagid":"/au","ext":{"data":{"pbadslot":"` + pad[:80] + `"}}}],"app":{"publisher":{"id":"111"},"name":"Demo"},"user":{"buyeruid":"` + pad + `","data":[{"segment":[{"signal":` + quoteJSON(signal) + `}]}]},"ext":{"prebid":{"bidderparams":{"pubmatic":{"wrapper":{"profileid":222,"versionid":1}}}}}}`
	return []byte(body)
}

var appLovinBody10k = makeAppLovinBody(10_000)

func appLovinRoundTripStdlib(body []byte) {
	signal, err := jsonparser.GetString(body, "user", "data", "[0]", "segment", "[0]", "signal")
	if err != nil {
		return
	}
	signalData := &openrtb2.BidRequest{}
	if err := json.Unmarshal([]byte(signal), signalData); err != nil {
		return
	}
	maxRequest := &openrtb2.BidRequest{}
	if err := json.Unmarshal(body, maxRequest); err != nil {
		return
	}
	_, _ = json.Marshal(maxRequest)
}

func appLovinRoundTripJSONIter(body []byte) {
	signal, err := jsonparser.GetString(body, "user", "data", "[0]", "segment", "[0]", "signal")
	if err != nil {
		return
	}
	ji := jsoniter.ConfigCompatibleWithStandardLibrary
	signalData := &openrtb2.BidRequest{}
	if err := ji.Unmarshal([]byte(signal), signalData); err != nil {
		return
	}
	maxRequest := &openrtb2.BidRequest{}
	if err := ji.Unmarshal(body, maxRequest); err != nil {
		return
	}
	_, _ = ji.Marshal(maxRequest)
}

func BenchmarkPhase1_AppLovinJSON_10k_OldStdlib(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(appLovinBody10k)))
	for i := 0; i < b.N; i++ {
		appLovinRoundTripStdlib(appLovinBody10k)
	}
}

func BenchmarkPhase1_AppLovinJSON_10k_NewJSONIter(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(appLovinBody10k)))
	for i := 0; i < b.N; i++ {
		appLovinRoundTripJSONIter(appLovinBody10k)
	}
}

func enrichApsRequestOld(body []byte, slotUUID, adUnitName string, profileID int) ([]byte, error) {
	// Old path always ran a full-document json.Valid before Sets.
	if !json.Valid(body) {
		return nil, fmt.Errorf("aps: unmarshal bid request: invalid JSON")
	}
	out := body
	var err error
	out, err = jsonparser.Set(out, []byte(strconv.Quote(slotUUID)), "imp", "[0]", "ext", "gpid")
	if err != nil {
		return nil, err
	}
	out, err = jsonparser.Set(out, []byte(strconv.Quote(adUnitName)), "imp", "[0]", "tagid")
	if err != nil {
		return nil, err
	}
	out, err = jsonparser.Set(out, []byte(strconv.Itoa(profileID)), "ext", "prebid", "bidderparams", "pubmatic", "wrapper", "profileid")
	return out, err
}

func BenchmarkPhase1_APSValid_10k_OldOnly(b *testing.B) {
	body := append([]byte(nil), body10kSDK...)
	b.ReportAllocs()
	b.SetBytes(int64(len(body)))
	for i := 0; i < b.N; i++ {
		if !json.Valid(body) {
			b.Fatal("invalid")
		}
	}
}

func BenchmarkPhase1_APSEnrich_10k_Old(b *testing.B) {
	// Copy once so each iteration starts from pristine bytes if Set ever aliases.
	src := append([]byte(nil), body10kSDK...)
	slotUUID := "3fa85f64-5717-4562-b3fc-2c963f66afa6"
	b.ReportAllocs()
	b.SetBytes(int64(len(src)))
	for i := 0; i < b.N; i++ {
		body := append([]byte(nil), src...)
		if _, err := enrichApsRequestOld(body, slotUUID, "ow-ad-unit", 10042); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPhase1_APSEnrich_10k_New(b *testing.B) {
	ctrl := gomock.NewController(b)
	defer ctrl.Finish()
	mc := mock_cache.NewMockCache(ctrl)
	mc.EXPECT().GetApsOwMapping(gomock.Any()).Return("ow-ad-unit", 10042, true).AnyTimes()

	src := append([]byte(nil), body10kSDK...)
	b.ReportAllocs()
	b.SetBytes(int64(len(src)))
	for i := 0; i < b.N; i++ {
		body := append([]byte(nil), src...)
		out, err, _ := enrichApsRequest(body, mc, nil, "5890")
		if err != nil {
			b.Fatal(err)
		}
		_ = out
	}
}

func TestPhase1CompareFixtureSizes(t *testing.T) {
	if !json.Valid(body10kSDK) {
		t.Fatalf("body10kSDK invalid, len=%d", len(body10kSDK))
	}
	if !json.Valid(body50kSDK) {
		t.Fatalf("body50kSDK invalid, len=%d", len(body50kSDK))
	}
	if !json.Valid(appLovinBody10k) {
		t.Fatalf("appLovinBody10k invalid, len=%d", len(appLovinBody10k))
	}
	t.Logf("body10kSDK=%d appLovinBody10k=%d body50kSDK=%d", len(body10kSDK), len(appLovinBody10k), len(body50kSDK))
}
