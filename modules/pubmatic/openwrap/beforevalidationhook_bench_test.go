package openwrap

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/prebid/openrtb/v20/openrtb2"
	"github.com/prebid/prebid-server/v4/currency"
	"github.com/prebid/prebid-server/v4/hooks/hookstage"
	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/adapters"
	mock_cache "github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/cache/mock"
	mock_metrics "github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/metrics/mock"
	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/models"
	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/models/adunitconfig"
	mock_profilemetadata "github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/profilemetadata/mock"
	mock_feature "github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/publisherfeature/mock"
	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/wakanda"
	"github.com/prebid/prebid-server/v4/openrtb_ext"
	"github.com/prebid/prebid-server/v4/util/ptrutil"
)

// Existing size-matrix benches exercise SlotSelectionCache + AdUnitConfig updaters.
// _AU_ = reusable size-independent lookup; _AU_@_W_x_H_ = distinct banner/video sizes.
func BenchmarkHandleBeforeValidationHook_1Imp1Partner(b *testing.B) {
	b.Run("AU", func(b *testing.B) {
		benchmarkHandleBeforeValidationHook(b, benchOpts{impCount: 1, partnerCount: 1, configPattern: "_AU_"})
	})
	b.Run("AUWxH", func(b *testing.B) {
		benchmarkHandleBeforeValidationHook(b, benchOpts{impCount: 1, partnerCount: 1, configPattern: models.ADUNIT_SIZE_KGP})
	})
}

func BenchmarkHandleBeforeValidationHook_5Imp8Partner(b *testing.B) {
	b.Run("AU", func(b *testing.B) {
		benchmarkHandleBeforeValidationHook(b, benchOpts{impCount: 5, partnerCount: 8, configPattern: "_AU_"})
	})
	b.Run("AUWxH", func(b *testing.B) {
		benchmarkHandleBeforeValidationHook(b, benchOpts{impCount: 5, partnerCount: 8, configPattern: models.ADUNIT_SIZE_KGP})
	})
}

func BenchmarkHandleBeforeValidationHook_RegexKGP(b *testing.B) {
	benchmarkHandleBeforeValidationHook(b, benchOpts{impCount: 1, partnerCount: 1, regexKGP: true, configPattern: "_AU_"})
}

type benchOpts struct {
	impCount      int
	partnerCount  int
	regexKGP      bool
	configPattern string
}

func benchmarkHandleBeforeValidationHook(b *testing.B, opts benchOpts) {
	b.Helper()
	ctrl := gomock.NewController(b)
	defer ctrl.Finish()

	mockCache := mock_cache.NewMockCache(ctrl)
	mockEngine := mock_metrics.NewMockMetricsEngine(ctrl)
	mockFeature := mock_feature.NewMockFeature(ctrl)
	mockProfileMetaData := mock_profilemetadata.NewMockProfileMetaData(ctrl)

	// Metrics stay at 100% (PlatformPublisherPartnerReqStatsSamplePercent unset/0 → record all).
	mockEngine.EXPECT().RecordPublisherProfileRequests(gomock.Any(), gomock.Any()).AnyTimes()
	mockEngine.EXPECT().RecordPublisherRequests(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockEngine.EXPECT().RecordPlatformPublisherPartnerReqStats(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockEngine.EXPECT().RecordPreProcessingTimeStats(gomock.Any(), gomock.Any()).AnyTimes()
	mockEngine.EXPECT().RecordPreProcessingPhaseTime(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockEngine.EXPECT().RecordPartnerConfigErrors(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockEngine.EXPECT().RecordUidsCookieNotPresentErrorStats(gomock.Any(), gomock.Any()).AnyTimes()
	mockEngine.EXPECT().RecordBadRequests(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockEngine.EXPECT().RecordNobidErrPrebidServerRequests(gomock.Any(), gomock.Any()).AnyTimes()
	mockEngine.EXPECT().RecordPublisherInvalidProfileRequests(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockEngine.EXPECT().RecordImpDisabledViaConfigStats(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockFeature.EXPECT().IsEDSBlockedCountry(gomock.Any()).Return(false).AnyTimes()
	mockFeature.EXPECT().IsDynamicFloorEnabledPublisher(gomock.Any()).Return(false).AnyTimes()
	mockFeature.EXPECT().IsTBFFeatureEnabled(gomock.Any(), gomock.Any()).Return(false).AnyTimes()
	mockFeature.EXPECT().IsAnalyticsTrackingThrottled(gomock.Any(), gomock.Any()).Return(false, false).AnyTimes()
	mockFeature.EXPECT().IsMBMFPublisherEnabled(gomock.Any()).Return(false).AnyTimes()
	mockProfileMetaData.EXPECT().GetProfileTypePlatform(gomock.Any()).Return(0, false).AnyTimes()
	mockProfileMetaData.EXPECT().GetAppIntegrationPath(gomock.Any()).Return(0, false).AnyTimes()
	mockProfileMetaData.EXPECT().GetAppSubIntegrationPath(gomock.Any()).Return(models.AppSubIntegrationPath{}, false).AnyTimes()

	kgp := opts.configPattern
	if opts.regexKGP {
		kgp = models.REGEX_KGP
	}
	partnerConfigMap := make(map[int]map[string]string, opts.partnerCount+1)
	partnerConfigMap[models.VersionLevelConfigID] = map[string]string{
		models.DisplayVersionID: "1",
		models.PLATFORM_KEY:     models.PLATFORM_APP,
	}
	for i := 1; i <= opts.partnerCount; i++ {
		cfg := map[string]string{
			models.PARTNER_ID:          fmt.Sprintf("%d", i),
			models.PREBID_PARTNER_NAME: "appnexus",
			models.BidderCode:          "appnexus",
			models.SERVER_SIDE_FLAG:    "1",
			models.KEY_GEN_PATTERN:     kgp,
			models.TIMEOUT:             "200",
		}
		if i > 1 {
			cfg[models.BidderCode] = fmt.Sprintf("appnexus%d", i)
			cfg[models.IsAlias] = "1"
		}
		partnerConfigMap[i] = cfg
	}
	mockCache.EXPECT().GetPartnerConfigMap(gomock.Any(), gomock.Any(), gomock.Any()).Return(partnerConfigMap, nil).AnyTimes()
	mockCache.EXPECT().GetAdunitConfigFromCache(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Return(benchAdUnitConfig(opts.configPattern)).AnyTimes()
	mockCache.EXPECT().GetThrottlePartnersWithCriteria(gomock.Any()).Return(map[string]struct{}{}, nil).AnyTimes()

	if opts.regexKGP {
		mockCache.EXPECT().Get(gomock.Any()).Return(nil, false).AnyTimes()
		mockCache.EXPECT().Set(gomock.Any(), gomock.Any()).AnyTimes()
		mockCache.EXPECT().GetMappingsFromCacheV25(gomock.Any(), gomock.Any()).Return(map[string]models.SlotMapping{
			"adunit.*@div.*@.*": {
				SlotName: "adunit.*@div.*@.*",
				SlotMappings: map[string]interface{}{
					models.SITE_CACHE_KEY: "12313",
					models.TAG_CACHE_KEY:  "45343",
				},
			},
		}).AnyTimes()
		mockCache.EXPECT().GetSlotToHashValueMapFromCacheV25(gomock.Any(), gomock.Any()).Return(models.SlotMappingInfo{
			OrderedSlotList: []string{"adunit.*@div.*@.*"},
			HashValueMap:    map[string]string{"adunit.*@div.*@.*": "hash"},
		}).AnyTimes()
	} else {
		slotMap, ordered := benchPartnerSlotMappings(opts.configPattern)
		mockCache.EXPECT().GetMappingsFromCacheV25(gomock.Any(), gomock.Any()).Return(slotMap).AnyTimes()
		mockCache.EXPECT().GetSlotToHashValueMapFromCacheV25(gomock.Any(), gomock.Any()).Return(models.SlotMappingInfo{
			OrderedSlotList: ordered,
			HashValueMap:    map[string]string{ordered[0]: "hash"},
		}).AnyTimes()
	}

	adapters.InitBidders("./static/bidder-params/")
	// cfg left zero-value so PlatformPublisherPartnerReqStatsSamplePercent=0 → 100% metrics.
	m := OpenWrap{
		cache:           mockCache,
		metricEngine:    mockEngine,
		pubFeatures:     mockFeature,
		rateConvertor:   &currency.RateConverter{},
		profileMetaData: mockProfileMetaData,
	}

	impExt := json.RawMessage(`{"prebid":{}}`)
	if opts.regexKGP {
		impExt = json.RawMessage(`{"wrapper":{"div":"div1"},"prebid":{}}`)
	}
	imps := make([]openrtb2.Imp, opts.impCount)
	for i := 0; i < opts.impCount; i++ {
		imps[i] = benchImpression(i+1, impExt)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		reqCtx := cloneBenchRequestCtx()
		payload := hookstage.BeforeValidationRequestPayload{
			BidRequest: &openrtb2.BidRequest{
				ID:  "bench",
				Imp: append([]openrtb2.Imp(nil), imps...),
				Site: &openrtb2.Site{
					Domain:    "test.com",
					Page:      "www.test.com",
					Publisher: &openrtb2.Publisher{ID: "5890"},
				},
				Device: &openrtb2.Device{
					UA: "Mozilla/5.0",
					IP: "123.145.167.10",
				},
				Ext: json.RawMessage(`{"prebid":{},"wrapper":{"profileid":1234,"versionid":1}}`),
			},
		}
		moduleCtx := hookstage.ModuleInvocationContext{
			ModuleContext: moduleContextFromMap(map[string]any{"rctx": reqCtx}),
		}
		b.StartTimer()
		result, err := m.handleBeforeValidationHook(context.Background(), moduleCtx, payload)
		if err != nil {
			b.Fatal(err)
		}
		if result.Reject {
			b.Fatalf("hook rejected NbrCode=%d errors=%v", result.NbrCode, result.Errors)
		}
		for _, mut := range result.ChangeSet.Mutations() {
			if _, err := mut.Apply(payload); err != nil {
				b.Fatal(err)
			}
		}
	}
}

// benchImpression includes banner+video so AdUnitConfig updaters hit selectSlot more than once,
// and a banner with Format+Ext so ImpCtx banner deep-copy cost is measurable on Phase 1.
func benchImpression(n int, impExt json.RawMessage) openrtb2.Imp {
	return openrtb2.Imp{
		ID:    fmt.Sprintf("imp-%d", n),
		TagID: "adunit",
		Banner: &openrtb2.Banner{
			W: ptrInt64(300),
			H: ptrInt64(250),
			Format: []openrtb2.Format{
				{W: 300, H: 250},
				{W: 728, H: 90},
			},
			Ext: json.RawMessage(`{"prebid":{"bidder":{}},"data":{"pbAdSlot":"/bench/adunit"}}`),
		},
		Video: &openrtb2.Video{
			W:     ptrInt64(640),
			H:     ptrInt64(480),
			MIMEs: []string{"video/mp4"},
		},
		Ext: impExt,
	}
}

func benchAdUnitConfig(pattern string) *adunitconfig.AdUnitConfig {
	enabled := true
	slotCfg := &adunitconfig.AdConfig{
		Banner: &adunitconfig.Banner{Enabled: &enabled},
		Video:  &adunitconfig.Video{Enabled: ptrutil.ToPtr(true)},
		Native: &adunitconfig.Native{Enabled: ptrutil.ToPtr(true)},
	}
	cfg := &adunitconfig.AdUnitConfig{
		ConfigPattern: pattern,
		Config:        map[string]*adunitconfig.AdConfig{},
	}
	switch pattern {
	case models.ADUNIT_SIZE_KGP:
		// Distinct size-dependent keys: banner 300x250 vs video 640x480 (native uses 1x1).
		cfg.Config["adunit@300x250"] = slotCfg
		cfg.Config["adunit@640x480"] = slotCfg
		cfg.Config["adunit@1x1"] = slotCfg
	default:
		// Size-independent reusable lookup for banner/video/native.
		cfg.Config["adunit"] = slotCfg
	}
	return cfg
}

func benchPartnerSlotMappings(pattern string) (map[string]models.SlotMapping, []string) {
	mk := func(name string) models.SlotMapping {
		return models.SlotMapping{
			SlotName: name,
			SlotMappings: map[string]interface{}{
				models.SITE_CACHE_KEY: "12313",
				models.TAG_CACHE_KEY:  "45343",
			},
		}
	}
	if pattern == models.ADUNIT_SIZE_KGP {
		names := []string{"adunit@300x250", "adunit@640x480", "adunit@728x90", "adunit@1x1"}
		m := make(map[string]models.SlotMapping, len(names))
		for _, n := range names {
			m[n] = mk(n)
		}
		return m, names
	}
	return map[string]models.SlotMapping{"adunit": mk("adunit")}, []string{"adunit"}
}

func cloneBenchRequestCtx() models.RequestCtx {
	return models.RequestCtx{
		PubIDStr:     "5890",
		PubID:        5890,
		ProfileID:    1234,
		DisplayID:    1,
		ProfileIDStr: "1234",
		Platform:     "in-app",
		Endpoint:     models.EndpointV25,
		DeviceCtx:    models.DeviceCtx{UA: "go-test", IP: "127.0.0.1", Country: "IND", DerivedCountryCode: "IN"},
		UidCookie: &http.Cookie{
			Name:  "uids",
			Value: "bench",
		},
		Aliases:          make(map[string]string),
		ImpBidCtx:        make(map[string]models.ImpCtx),
		PrebidBidderCode: make(map[string]string),
		SeatNonBids:      make(map[string][]openrtb_ext.NonBid),
		WakandaDebug:     &wakanda.Debug{},
	}
}

func ptrInt64(v int64) *int64 { return &v }
