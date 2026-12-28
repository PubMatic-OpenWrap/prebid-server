package bidderparams

import (
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/prebid/openrtb/v20/openrtb2"
	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/cache"
	mock_cache "github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/cache/mock"
	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/models"
	"github.com/stretchr/testify/assert"
)

func TestGetSlotMeta(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCache := mock_cache.NewMockCache(ctrl)

	type args struct {
		rctx       models.RequestCtx
		cache      cache.Cache
		bidRequest openrtb2.BidRequest
		imp        openrtb2.Imp
		impExt     models.ImpExtension
		partnerID  int
	}
	type want struct {
		slots           []string
		slotMap         map[string]models.SlotMapping
		slotMappingInfo models.SlotMappingInfo
		hw              [][2]int64
	}
	tests := []struct {
		name  string
		args  args
		setup func()
		want  want
	}{
		{
			name: "Test_value_other_than_2_and_got_slot_map_empty_from_cache",
			args: args{
				rctx: models.RequestCtx{
					IsTestRequest: 1,
				},
				cache:     mockCache,
				partnerID: 1,
			},
			setup: func() {
				mockCache.EXPECT().GetMappingsFromCacheV25(models.RequestCtx{
					IsTestRequest: 1,
				}, 1).Return(nil)
			},
			want: want{
				slots:           nil,
				slotMap:         nil,
				slotMappingInfo: models.SlotMappingInfo{},
				hw:              nil,
			},
		},
		{
			name: "Test_value_other_than_2_and_got_slotMappingInfo_OrderedSlotList_empty_from_cache",
			args: args{
				rctx: models.RequestCtx{
					IsTestRequest: 1,
				},
				cache:     mockCache,
				partnerID: 1,
			},
			setup: func() {
				mockCache.EXPECT().GetMappingsFromCacheV25(models.RequestCtx{
					IsTestRequest: 1,
				}, 1).Return(map[string]models.SlotMapping{
					"test": {
						PartnerId: 1,
					},
				})
				mockCache.EXPECT().GetSlotToHashValueMapFromCacheV25(models.RequestCtx{
					IsTestRequest: 1,
				}, 1).Return(models.SlotMappingInfo{
					OrderedSlotList: []string{},
				})
			},
			want: want{
				slots:           nil,
				slotMap:         nil,
				slotMappingInfo: models.SlotMappingInfo{},
				hw:              nil,
			},
		},
		{
			name: "Test_value_is_2_but_partner_is_other_than_pubmatic_got_slotMappingInfo_OrderedSlotList_empty_from_cache",
			args: args{
				rctx: models.RequestCtx{
					IsTestRequest: 2,
					PartnerConfigMap: map[int]map[string]string{
						2: {
							"biddercode": "appnexus",
						},
					},
				},
				cache:     mockCache,
				partnerID: 2,
			},
			setup: func() {
				mockCache.EXPECT().GetMappingsFromCacheV25(models.RequestCtx{
					IsTestRequest: 2,
					PartnerConfigMap: map[int]map[string]string{
						2: {
							"biddercode": "appnexus",
						},
					},
				}, 2).Return(map[string]models.SlotMapping{
					"test": {
						PartnerId: 2,
					},
				})
				mockCache.EXPECT().GetSlotToHashValueMapFromCacheV25(models.RequestCtx{
					IsTestRequest: 2,
					PartnerConfigMap: map[int]map[string]string{
						2: {
							"biddercode": "appnexus",
						},
					},
				}, 2).Return(models.SlotMappingInfo{
					OrderedSlotList: []string{},
				})
			},
			want: want{
				slots:           nil,
				slotMap:         nil,
				slotMappingInfo: models.SlotMappingInfo{},
				hw:              nil,
			},
		},
		{
			name: "Other_than_test_request_and_got_slot_map_and_slotMappingInfo_from_the_chche",
			args: args{
				rctx: models.RequestCtx{
					IsTestRequest: 0,
					PartnerConfigMap: map[int]map[string]string{
						1: {
							"kgp": "_AU_",
						},
					},
				},
				cache:     mockCache,
				partnerID: 1,
				imp:       getTestImp("/Test_Adunti1234", true, false),
				impExt: models.ImpExtension{
					Wrapper: &models.ExtImpWrapper{
						Div: "Div1",
					},
				},
			},
			setup: func() {
				mockCache.EXPECT().GetMappingsFromCacheV25(models.RequestCtx{
					IsTestRequest: 0,
					PartnerConfigMap: map[int]map[string]string{
						1: {
							"kgp": "_AU_",
						},
					},
				}, 1).Return(map[string]models.SlotMapping{
					"test": {
						PartnerId: 1,
					},
				})
				mockCache.EXPECT().GetSlotToHashValueMapFromCacheV25(models.RequestCtx{
					IsTestRequest: 0,
					PartnerConfigMap: map[int]map[string]string{
						1: {
							"kgp": "_AU_",
						},
					},
				}, 1).Return(models.SlotMappingInfo{
					OrderedSlotList: []string{"test", "test1"},
				})
			},
			want: want{
				slots: []string{"/Test_Adunti1234", "/Test_Adunti1234"},
				slotMap: map[string]models.SlotMapping{
					"test": {
						PartnerId: 1,
					},
				},
				slotMappingInfo: models.SlotMappingInfo{
					OrderedSlotList: []string{"test", "test1"},
				},
				hw: [][2]int64{
					{300, 200},
					{500, 400},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				tt.setup()
			}
			got, got1, got2, got3 := getSlotMeta(tt.args.rctx, tt.args.cache, tt.args.bidRequest, tt.args.imp, tt.args.impExt, tt.args.partnerID)
			assert.Equal(t, tt.want.slots, got)
			assert.Equal(t, tt.want.slotMap, got1)
			assert.Equal(t, tt.want.slotMappingInfo, got2)
			assert.Equal(t, tt.want.hw, got3)
		})
	}
}

func TestPrefetchPartnerSlotMetaAndGetSlotMeta(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCache := mock_cache.NewMockCache(ctrl)

	w728, h90 := int64(728), int64(90)
	slotMap := map[string]models.SlotMapping{
		"test": {PartnerId: 1},
	}
	slotMappingInfo := models.SlotMappingInfo{
		OrderedSlotList: []string{"test", "test1"},
	}
	partnerConfigMap := map[int]map[string]string{
		1: {"kgp": "_AU_@_W_x_H_"},
	}

	type args struct {
		rctx       models.RequestCtx
		cache      cache.Cache
		bidRequest openrtb2.BidRequest
		imp        openrtb2.Imp
		impExt     models.ImpExtension
		partnerID  int
	}
	type want struct {
		slots           []string
		slotMap         map[string]models.SlotMapping
		slotMappingInfo models.SlotMappingInfo
		hw              [][2]int64
		inPartnerMeta   bool
	}
	tests := []struct {
		name  string
		args  args
		setup func()
		want  want
	}{
		{
			name: "fetches_slot_meta_from_cache_for_imp",
			args: args{
				rctx: models.RequestCtx{
					IsTestRequest:    0,
					PartnerConfigMap: partnerConfigMap,
					PartnerSlotMeta:  map[int]models.PartnerSlotMeta{},
				},
				cache:     mockCache,
				imp:       getTestImp("/Test_Adunti1234", true, false),
				impExt:    models.ImpExtension{Wrapper: &models.ExtImpWrapper{Div: "Div1"}},
				partnerID: 1,
			},
			setup: func() {
				mockCache.EXPECT().GetMappingsFromCacheV25(gomock.Any(), 1).Return(slotMap)
				mockCache.EXPECT().GetSlotToHashValueMapFromCacheV25(gomock.Any(), 1).Return(slotMappingInfo)
			},
			want: want{
				slots:           []string{"/Test_Adunti1234@200x300", "/Test_Adunti1234@400x500"},
				slotMap:         slotMap,
				slotMappingInfo: slotMappingInfo,
				hw:              [][2]int64{{300, 200}, {500, 400}},
				inPartnerMeta:   true,
			},
		},
		{
			name: "uses_prefetched_partner_slot_meta_without_cache_for_different_tag_and_sizes",
			args: args{
				rctx: models.RequestCtx{
					IsTestRequest:    0,
					PartnerConfigMap: partnerConfigMap,
					PartnerSlotMeta: map[int]models.PartnerSlotMeta{
						1: {
							SlotMap:         slotMap,
							SlotMappingInfo: slotMappingInfo,
						},
					},
				},
				cache: mockCache,
				imp: openrtb2.Imp{
					ID:    "222",
					TagID: "/Other_Adunit5678",
					Banner: &openrtb2.Banner{
						W: &w728,
						H: &h90,
						Format: []openrtb2.Format{
							{W: 970, H: 250},
						},
					},
				},
				impExt:    models.ImpExtension{Wrapper: &models.ExtImpWrapper{Div: "Div2"}},
				partnerID: 1,
			},
			want: want{
				slots:           []string{"/Other_Adunit5678@728x90", "/Other_Adunit5678@970x250"},
				slotMap:         slotMap,
				slotMappingInfo: slotMappingInfo,
				hw:              [][2]int64{{90, 728}, {250, 970}},
				inPartnerMeta:   true,
			},
		},
		{
			name: "cached_miss_returns_early_without_refetch",
			args: args{
				rctx: models.RequestCtx{
					IsTestRequest:    0,
					PartnerConfigMap: partnerConfigMap,
					PartnerSlotMeta: map[int]models.PartnerSlotMeta{
						1: {}, // presence means already fetched; nil SlotMap is a miss
					},
				},
				cache:     mockCache,
				imp:       getTestImp("/Test_Adunti1234", true, false),
				impExt:    models.ImpExtension{Wrapper: &models.ExtImpWrapper{Div: "Div1"}},
				partnerID: 1,
			},
			want: want{
				slots:           nil,
				slotMap:         nil,
				slotMappingInfo: models.SlotMappingInfo{},
				hw:              nil,
				inPartnerMeta:   true,
			},
		},
		{
			name: "skip_lookups_pubmatic_test2_still_generates_slot_names",
			args: args{
				rctx: models.RequestCtx{
					IsTestRequest: models.TestValueTwo,
					PartnerConfigMap: map[int]map[string]string{
						1: {
							models.KEY_GEN_PATTERN: "_AU_@_W_x_H_",
							models.BidderCode:      models.BidderPubMatic,
						},
					},
					PartnerSlotMeta: map[int]models.PartnerSlotMeta{},
				},
				cache:     mockCache,
				imp:       getTestImp("/Test_Adunti1234", true, false),
				impExt:    models.ImpExtension{Wrapper: &models.ExtImpWrapper{Div: "Div1"}},
				partnerID: 1,
			},
			want: want{
				slots:           []string{"/Test_Adunti1234@200x300", "/Test_Adunti1234@400x500"},
				slotMap:         nil,
				slotMappingInfo: models.SlotMappingInfo{},
				hw:              [][2]int64{{300, 200}, {500, 400}},
				inPartnerMeta:   true,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				tt.setup()
			}
			got, got1, got2, got3 := getSlotMeta(tt.args.rctx, tt.args.cache, tt.args.bidRequest, tt.args.imp, tt.args.impExt, tt.args.partnerID)
			assert.Equal(t, tt.want.slots, got)
			assert.Equal(t, tt.want.slotMap, got1)
			assert.Equal(t, tt.want.slotMappingInfo, got2)
			assert.Equal(t, tt.want.hw, got3)
			_, ok := tt.args.rctx.PartnerSlotMeta[tt.args.partnerID]
			assert.Equal(t, tt.want.inPartnerMeta, ok)
		})
	}
}

func TestGetDefaultMappingKGP(t *testing.T) {
	type args struct {
		keyGenPattern string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "empty_keyGenPattern",
			args: args{
				keyGenPattern: "",
			},
			want: "",
		},
		{
			name: "keyGenPattern_contains_@_W_x_H_",
			args: args{
				keyGenPattern: "_AU_@_W_x_H_",
			},
			want: "_AU_",
		},
		{
			name: "keyGenPattern_contains_only_AU_",
			args: args{
				keyGenPattern: "_AU_",
			},
			want: "_AU_",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getDefaultMappingKGP(tt.args.keyGenPattern)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestGetSlotMappings(t *testing.T) {
	type args struct {
		matchedSlot    string
		matchedPattern string
		slotMap        map[string]models.SlotMapping
	}
	tests := []struct {
		name string
		args args
		want map[string]interface{}
	}{
		{
			name: "found_matched_slot",
			args: args{
				matchedSlot:    "/Test_Adunit1234",
				matchedPattern: "",
				slotMap: map[string]models.SlotMapping{
					"/test_adunit1234": {
						SlotMappings: map[string]interface{}{
							models.SITE_CACHE_KEY: "12313",
							models.TAG_CACHE_KEY:  "45343",
						},
					},
				},
			},
			want: map[string]interface{}{
				models.SITE_CACHE_KEY: "12313",
				models.TAG_CACHE_KEY:  "45343",
			},
		},
		{
			name: "found_matched_pattern",
			args: args{
				matchedSlot:    "au123@div1@728x90",
				matchedPattern: "au1.*@div.*@.*",
				slotMap: map[string]models.SlotMapping{
					"au1.*@div.*@.*": {
						SlotMappings: map[string]interface{}{
							models.SITE_CACHE_KEY: "12313",
							models.TAG_CACHE_KEY:  "45343",
						},
					},
				},
			},
			want: map[string]interface{}{
				models.SITE_CACHE_KEY: "12313",
				models.TAG_CACHE_KEY:  "45343",
			},
		},
		{
			name: "not_found_matched_slot_as_well_as_matched_pattern",
			args: args{
				matchedSlot:    "",
				matchedPattern: "",
				slotMap:        map[string]models.SlotMapping{},
			},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getSlotMappings(tt.args.matchedSlot, tt.args.matchedPattern, tt.args.slotMap)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestGetMatchingSlot(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockCache := mock_cache.NewMockCache(ctrl)

	type args struct {
		rctx            models.RequestCtx
		cache           cache.Cache
		slot            string
		slotMap         map[string]models.SlotMapping
		slotMappingInfo models.SlotMappingInfo
		isRegexKGP      bool
		partnerID       int
	}
	type want struct {
		matchedSlot    string
		matchedPattern string
	}
	tests := []struct {
		name  string
		args  args
		setup func()
		want  want
	}{
		{
			name: "Found_exact_match_slot",
			args: args{
				slotMap: map[string]models.SlotMapping{
					"/test_adunit1234": {
						PartnerId: 1,
						AdapterId: 1,
						VersionId: 1,
						SlotName:  "/Test_Adunit1234",
					},
				},
				slot: "/Test_Adunit1234",
			},
			want: want{
				matchedSlot:    "/Test_Adunit1234",
				matchedPattern: "",
			},
		},
		{
			name: "Not_found_exact_match_and_not_regex_as_well",
			args: args{
				slotMap:    map[string]models.SlotMapping{},
				isRegexKGP: false,
			},
			want: want{
				matchedSlot:    "",
				matchedPattern: "",
			},
		},
		{
			name: "found_matced_regex_slot",
			args: args{
				rctx: models.RequestCtx{
					PubID:     5890,
					ProfileID: 123,
					DisplayID: 1,
				},
				partnerID: 1,
				slot:      "AU123@Div1@728x90",
				slotMappingInfo: models.SlotMappingInfo{
					OrderedSlotList: []string{"*", ".*@.*@.*"},
					HashValueMap: map[string]string{
						".*@.*@.*": "2aa34b52a9e941c1594af7565e599c8d", // Code should match the given slot name with this regex
					},
				},
				slotMap: map[string]models.SlotMapping{
					"AU123@Div1@728x90": {
						SlotMappings: map[string]interface{}{
							"site":  "123123",
							"adtag": "45343",
						},
					},
				},
				cache:      mockCache,
				isRegexKGP: true,
			},
			setup: func() {
				mockCache.EXPECT().Get("psregex_5890_123_1_1_AU123@Div1@728x90").Return(nil, false)
				mockCache.EXPECT().Set("psregex_5890_123_1_1_AU123@Div1@728x90", regexSlotEntry{SlotName: "AU123@Div1@728x90", RegexPattern: ".*@.*@.*"}).Times(1)
			},
			want: want{
				matchedSlot:    "AU123@Div1@728x90",
				matchedPattern: ".*@.*@.*",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				tt.setup()
			}
			got, got1 := GetMatchingSlot(tt.args.rctx, tt.args.cache, tt.args.slot, tt.args.slotMap, tt.args.slotMappingInfo, tt.args.isRegexKGP, tt.args.partnerID)
			assert.Equal(t, tt.want.matchedSlot, got)
			assert.Equal(t, tt.want.matchedPattern, got1)
		})
	}
}

func TestGetRegexMatchingSlot(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	type args struct {
		rctx            models.RequestCtx
		slot            string
		slotMap         map[string]models.SlotMapping
		slotMappingInfo models.SlotMappingInfo
		partnerID       int
	}
	type want struct {
		matchedSlot  string
		regexPattern string
	}
	tests := []struct {
		name  string
		args  args
		setup func() cache.Cache
		want  want
	}{
		{
			name: "happy_path_found_matched_regex_slot_entry_in_cahe",
			args: args{
				rctx: models.RequestCtx{
					PubID:     5890,
					ProfileID: 123,
					DisplayID: 1,
				},
				partnerID: 1,
				slot:      "/Test_Adunit1234",
			},
			setup: func() cache.Cache {
				mockCache := mock_cache.NewMockCache(ctrl)
				mockCache.EXPECT().Get("psregex_5890_123_1_1_/Test_Adunit1234").Return(interface{}(regexSlotEntry{SlotName: "/Test_Adunit1234", RegexPattern: "2aa34b52a9e941c1594af7565e599c8d"}), true)
				return mockCache
			},
			want: want{
				matchedSlot:  "/Test_Adunit1234",
				regexPattern: "2aa34b52a9e941c1594af7565e599c8d",
			},
		},
		{
			name: "not_found_matched_regex_slot_entry_in_cache",
			args: args{
				rctx: models.RequestCtx{
					PubID:     5890,
					ProfileID: 123,
					DisplayID: 1,
				},
				partnerID: 1,
				slot:      "AU123@Div1@728x90",
				slotMappingInfo: models.SlotMappingInfo{
					OrderedSlotList: []string{"AU1.*@Div.*@.*", ".*@.*@.*"},
					HashValueMap: map[string]string{
						"AU1.*@Div.*@.*": "2aa34b52a9e941c1594af7565e599c8d",
						".*@.*@.*":       "2aa34b52a9e941c1594af7565e599c8d",
					},
				},
				slotMap: map[string]models.SlotMapping{
					"AU123@Div1@728x90": {
						SlotMappings: map[string]interface{}{
							"site":  "123123",
							"adtag": "45343",
						},
					},
				},
			},
			setup: func() cache.Cache {
				mockCache := mock_cache.NewMockCache(ctrl)
				mockCache.EXPECT().Get("psregex_5890_123_1_1_AU123@Div1@728x90").Return(nil, false)
				mockCache.EXPECT().Set("psregex_5890_123_1_1_AU123@Div1@728x90", regexSlotEntry{SlotName: "AU123@Div1@728x90", RegexPattern: "AU1.*@Div.*@.*"}).Times(1)
				return mockCache
			},
			want: want{
				matchedSlot:  "AU123@Div1@728x90",
				regexPattern: "AU1.*@Div.*@.*",
			},
		},
		{
			name: "not_found_matched_regex_slot_entry_in_cache_case_Insensitive_Adslot",
			args: args{
				rctx: models.RequestCtx{
					PubID:     5890,
					ProfileID: 123,
					DisplayID: 1,
				},
				partnerID: 1,
				slot:      "au123@Div1@728x90",
				slotMappingInfo: models.SlotMappingInfo{
					OrderedSlotList: []string{"AU1.*@Div.*@.*", ".*@.*@.*"},
					HashValueMap: map[string]string{
						"AU1.*@Div.*@.*": "2aa34b52a9e941c1594af7565e599c8d",
						".*@.*@.*":       "2aa34b52a9e941c1594af7565e599c8d",
					},
				},
				slotMap: map[string]models.SlotMapping{
					"au123@Div1@728x90": {
						SlotMappings: map[string]interface{}{
							"site":  "123123",
							"adtag": "45343",
						},
					},
				},
			},
			setup: func() cache.Cache {
				mockCache := mock_cache.NewMockCache(ctrl)
				mockCache.EXPECT().Get("psregex_5890_123_1_1_au123@Div1@728x90").Return(nil, false)
				mockCache.EXPECT().Set("psregex_5890_123_1_1_au123@Div1@728x90", regexSlotEntry{SlotName: "au123@Div1@728x90", RegexPattern: "AU1.*@Div.*@.*"}).Times(1)
				return mockCache
			},
			want: want{
				matchedSlot:  "au123@Div1@728x90",
				regexPattern: "AU1.*@Div.*@.*",
			},
		},
		{
			name: "not_found_matched_regex_slot_entry_in_cache_cache_Incorrecct_regex",
			args: args{
				rctx: models.RequestCtx{
					PubID:     5890,
					ProfileID: 123,
					DisplayID: 1,
				},
				partnerID: 1,
				slot:      "au123@Div1@728x90",
				slotMappingInfo: models.SlotMappingInfo{
					OrderedSlotList: []string{"*@Div.*@*"},
					HashValueMap: map[string]string{
						"*@Div.*@*": "2aa34b52a9e941c1594af7565e599c8d",
					},
				},
				slotMap: map[string]models.SlotMapping{
					"au123@Div1@728x90": {
						SlotMappings: map[string]interface{}{
							"site":  "123123",
							"adtag": "45343",
						},
					},
				},
			},
			setup: func() cache.Cache {
				mockCache := mock_cache.NewMockCache(ctrl)
				mockCache.EXPECT().Get("psregex_5890_123_1_1_au123@Div1@728x90").Return(nil, false)
				return mockCache
			},
			want: want{
				matchedSlot:  "",
				regexPattern: "",
			},
		},
		{
			name: "not_found_matched_regex_slot_entry_in_cache_cache_Invalid_regex_pattern",
			args: args{
				rctx: models.RequestCtx{
					PubID:     5890,
					ProfileID: 123,
					DisplayID: 1,
				},
				partnerID: 1,
				slot:      "AU123@Div1@728x90",
				slotMappingInfo: models.SlotMappingInfo{
					OrderedSlotList: []string{"*", ".*@.*@.*"},
					HashValueMap: map[string]string{
						"*":        "2aa34b52a9e941c1594af7565e599c8d", // Invalid regex pattern
						".*@.*@.*": "2aa34b52a9e941c1594af7565e599c8d", // Code should match the given slot name with this regex
					},
				},
				slotMap: map[string]models.SlotMapping{
					"AU123@Div1@728x90": {
						SlotMappings: map[string]interface{}{
							"site":  "123123",
							"adtag": "45343",
						},
					},
				},
			},
			setup: func() cache.Cache {
				mockCache := mock_cache.NewMockCache(ctrl)
				mockCache.EXPECT().Get("psregex_5890_123_1_1_AU123@Div1@728x90").Return(nil, false)
				mockCache.EXPECT().Set("psregex_5890_123_1_1_AU123@Div1@728x90", regexSlotEntry{SlotName: "AU123@Div1@728x90", RegexPattern: ".*@.*@.*"}).Times(1)
				return mockCache
			},
			want: want{
				matchedSlot:  "AU123@Div1@728x90",
				regexPattern: ".*@.*@.*",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache := tt.setup()
			got, got1 := GetRegexMatchingSlot(tt.args.rctx, cache, tt.args.slot, tt.args.slotMap, tt.args.slotMappingInfo, tt.args.partnerID)
			assert.Equal(t, tt.want.matchedSlot, got)
			assert.Equal(t, tt.want.regexPattern, got1)
		})
	}
}

func BenchmarkGetRegexMatchingSlot(b *testing.B) {
	ctrl := gomock.NewController(b)
	defer ctrl.Finish()
	mockCache := mock_cache.NewMockCache(ctrl)
	mockCache.EXPECT().Get(gomock.Any()).Return(nil, false).AnyTimes()
	mockCache.EXPECT().Set(gomock.Any(), gomock.Any()).AnyTimes()

	rctx := models.RequestCtx{PubID: 5890, ProfileID: 123, DisplayID: 1}
	slotMappingInfo := models.SlotMappingInfo{
		OrderedSlotList: []string{"AU1.*@Div.*@.*", ".*@.*@.*"},
	}
	slot := "AU123@Div1@728x90"

	// Warm compiled regex cache.
	GetRegexMatchingSlot(rctx, mockCache, slot, nil, slotMappingInfo, 1)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GetRegexMatchingSlot(rctx, mockCache, slot, nil, slotMappingInfo, 1)
	}
}
