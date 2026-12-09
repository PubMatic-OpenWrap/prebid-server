package adunitconfig

import (
	"testing"

	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/models"
	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/models/adunitconfig"
	"github.com/prebid/prebid-server/v4/util/ptrutil"
	"github.com/stretchr/testify/assert"
)

func TestSlotSelectionCache_SelectSlot(t *testing.T) {
	enabled := true
	auCfg := &adunitconfig.AdConfig{Banner: &adunitconfig.Banner{Enabled: &enabled}}
	cfg300 := &adunitconfig.AdConfig{Banner: &adunitconfig.Banner{Enabled: &enabled}}
	cfg640 := &adunitconfig.AdConfig{Video: &adunitconfig.Video{Enabled: &enabled}}
	regexCfg := &adunitconfig.AdConfig{Video: &adunitconfig.Video{Enabled: ptrutil.ToPtr(true)}}

	type args struct {
		nilCache bool
		rCtx     models.RequestCtx
		h, w     int64
		tagid    string
		div      string
	}
	type want struct {
		config       *adunitconfig.AdConfig
		slotName     string
		isRegex      bool
		matchedRegex string
		cacheLen     *int
		sameAsWarmed bool
	}
	tests := []struct {
		name  string
		args  args
		setup func(cache *SlotSelectionCache, rCtx models.RequestCtx) *adunitconfig.AdConfig
		want  want
	}{
		{
			name: "nil_receiver_bypasses_cache_and_delegates_to_selectSlot",
			args: args{
				nilCache: true,
				rCtx: models.RequestCtx{
					AdUnitConfig: &adunitconfig.AdUnitConfig{
						ConfigPattern: "_AU_",
						Config:        map[string]*adunitconfig.AdConfig{"adunit": auCfg},
					},
					Source: "web",
				},
				h: 250, w: 300, tagid: "adunit", div: "div",
			},
			want: want{config: auCfg, slotName: "adunit"},
		},
		{
			name: "size_independent_AU_exact_match",
			args: args{
				rCtx: models.RequestCtx{
					AdUnitConfig: &adunitconfig.AdUnitConfig{
						ConfigPattern: "_AU_",
						Config:        map[string]*adunitconfig.AdConfig{"adunit": auCfg},
					},
					Source: "web",
				},
				h: 250, w: 300, tagid: "adunit", div: "div",
			},
			want: want{config: auCfg, slotName: "adunit", cacheLen: ptrutil.ToPtr(1)},
		},
		{
			name: "size_independent_AU_reuses_entry_for_different_size",
			args: args{
				rCtx: models.RequestCtx{
					AdUnitConfig: &adunitconfig.AdUnitConfig{
						ConfigPattern: "_AU_",
						Config:        map[string]*adunitconfig.AdConfig{"adunit": auCfg},
					},
					Source: "web",
				},
				h: 480, w: 640, tagid: "adunit", div: "div",
			},
			setup: func(cache *SlotSelectionCache, rCtx models.RequestCtx) *adunitconfig.AdConfig {
				cfg, _, _, _ := cache.selectSlot(rCtx, 250, 300, "adunit", "div", rCtx.Source)
				return cfg
			},
			want: want{config: auCfg, slotName: "adunit", cacheLen: ptrutil.ToPtr(1), sameAsWarmed: true},
		},
		{
			name: "size_independent_AU_reuses_entry_for_native_1x1",
			args: args{
				rCtx: models.RequestCtx{
					AdUnitConfig: &adunitconfig.AdUnitConfig{
						ConfigPattern: "_AU_",
						Config:        map[string]*adunitconfig.AdConfig{"adunit": auCfg},
					},
					Source: "web",
				},
				h: 1, w: 1, tagid: "adunit", div: "div",
			},
			setup: func(cache *SlotSelectionCache, rCtx models.RequestCtx) *adunitconfig.AdConfig {
				cfg, _, _, _ := cache.selectSlot(rCtx, 250, 300, "adunit", "div", rCtx.Source)
				return cfg
			},
			want: want{config: auCfg, slotName: "adunit", cacheLen: ptrutil.ToPtr(1), sameAsWarmed: true},
		},
		{
			name: "size_independent_DIV_reuses_entry_for_different_size",
			args: args{
				rCtx: models.RequestCtx{
					AdUnitConfig: &adunitconfig.AdUnitConfig{
						ConfigPattern: "_DIV_",
						Config:        map[string]*adunitconfig.AdConfig{"div1": auCfg},
					},
					Source: "web",
				},
				h: 250, w: 300, tagid: "adunit", div: "div1",
			},
			setup: func(cache *SlotSelectionCache, rCtx models.RequestCtx) *adunitconfig.AdConfig {
				cfg, _, _, _ := cache.selectSlot(rCtx, 90, 728, "adunit", "div1", rCtx.Source)
				return cfg
			},
			want: want{config: auCfg, slotName: "div1", cacheLen: ptrutil.ToPtr(1), sameAsWarmed: true},
		},
		{
			name: "size_dependent_W_x_H_exact_match",
			args: args{
				rCtx: models.RequestCtx{
					AdUnitConfig: &adunitconfig.AdUnitConfig{
						ConfigPattern: "_AU_@_W_x_H_",
						Config: map[string]*adunitconfig.AdConfig{
							"adunit@300x250": cfg300,
							"adunit@640x480": cfg640,
						},
					},
					Source: "web",
				},
				h: 250, w: 300, tagid: "adunit", div: "div",
			},
			want: want{config: cfg300, slotName: "adunit@300x250", cacheLen: ptrutil.ToPtr(1)},
		},
		{
			name: "size_dependent_W_x_H_different_size_adds_new_entry",
			args: args{
				rCtx: models.RequestCtx{
					AdUnitConfig: &adunitconfig.AdUnitConfig{
						ConfigPattern: "_AU_@_W_x_H_",
						Config: map[string]*adunitconfig.AdConfig{
							"adunit@300x250": cfg300,
							"adunit@640x480": cfg640,
						},
					},
					Source: "web",
				},
				h: 480, w: 640, tagid: "adunit", div: "div",
			},
			setup: func(cache *SlotSelectionCache, rCtx models.RequestCtx) *adunitconfig.AdConfig {
				cfg, _, _, _ := cache.selectSlot(rCtx, 250, 300, "adunit", "div", rCtx.Source)
				return cfg
			},
			want: want{config: cfg640, slotName: "adunit@640x480", cacheLen: ptrutil.ToPtr(2)},
		},
		{
			name: "size_dependent_W_x_H_reuses_entry_for_same_size",
			args: args{
				rCtx: models.RequestCtx{
					AdUnitConfig: &adunitconfig.AdUnitConfig{
						ConfigPattern: "_AU_@_W_x_H_",
						Config: map[string]*adunitconfig.AdConfig{
							"adunit@300x250": cfg300,
							"adunit@640x480": cfg640,
						},
					},
					Source: "web",
				},
				h: 250, w: 300, tagid: "adunit", div: "div",
			},
			setup: func(cache *SlotSelectionCache, rCtx models.RequestCtx) *adunitconfig.AdConfig {
				cfg, _, _, _ := cache.selectSlot(rCtx, 250, 300, "adunit", "div", rCtx.Source)
				return cfg
			},
			want: want{config: cfg300, slotName: "adunit@300x250", cacheLen: ptrutil.ToPtr(1), sameAsWarmed: true},
		},
		{
			name: "size_dependent_native_1x1_does_not_use_banner_size_entry",
			args: args{
				rCtx: models.RequestCtx{
					AdUnitConfig: &adunitconfig.AdUnitConfig{
						ConfigPattern: "_AU_@_W_x_H_",
						Config: map[string]*adunitconfig.AdConfig{
							"adunit@300x250": cfg300,
							"adunit@1x1":     auCfg,
						},
					},
					Source: "web",
				},
				h: 1, w: 1, tagid: "adunit", div: "div",
			},
			setup: func(cache *SlotSelectionCache, rCtx models.RequestCtx) *adunitconfig.AdConfig {
				cfg, _, _, _ := cache.selectSlot(rCtx, 250, 300, "adunit", "div", rCtx.Source)
				return cfg
			},
			want: want{config: auCfg, slotName: "adunit@1x1", cacheLen: ptrutil.ToPtr(2)},
		},
		{
			name: "negative_lookup_returns_empty",
			args: args{
				rCtx: models.RequestCtx{
					AdUnitConfig: &adunitconfig.AdUnitConfig{
						ConfigPattern: "_AU_",
						Config:        map[string]*adunitconfig.AdConfig{},
					},
					Source: "web",
				},
				h: 250, w: 300, tagid: "missing", div: "div",
			},
			want: want{config: nil, slotName: "", cacheLen: ptrutil.ToPtr(1)},
		},
		{
			name: "negative_lookup_reuses_cached_miss_across_sizes",
			args: args{
				rCtx: models.RequestCtx{
					AdUnitConfig: &adunitconfig.AdUnitConfig{
						ConfigPattern: "_AU_",
						Config:        map[string]*adunitconfig.AdConfig{},
					},
					Source: "web",
				},
				h: 480, w: 640, tagid: "missing", div: "div",
			},
			setup: func(cache *SlotSelectionCache, rCtx models.RequestCtx) *adunitconfig.AdConfig {
				cfg, _, _, _ := cache.selectSlot(rCtx, 250, 300, "missing", "div", rCtx.Source)
				return cfg
			},
			want: want{config: nil, slotName: "", cacheLen: ptrutil.ToPtr(1), sameAsWarmed: true},
		},
		{
			name: "regex_match_returns_isRegex_and_matchedRegex",
			args: args{
				rCtx: models.RequestCtx{
					AdUnitConfig: &adunitconfig.AdUnitConfig{
						ConfigPattern: "_AU_",
						Regex:         true,
						Config: map[string]*adunitconfig.AdConfig{
							"^adunit.*$": regexCfg,
						},
					},
					Source: "web",
				},
				h: 250, w: 300, tagid: "adunit123", div: "div",
			},
			want: want{
				config:       regexCfg,
				slotName:     "adunit123",
				isRegex:      true,
				matchedRegex: "^adunit.*$",
				cacheLen:     ptrutil.ToPtr(1),
			},
		},
		{
			name: "regex_match_reuses_cached_flags",
			args: args{
				rCtx: models.RequestCtx{
					AdUnitConfig: &adunitconfig.AdUnitConfig{
						ConfigPattern: "_AU_",
						Regex:         true,
						Config: map[string]*adunitconfig.AdConfig{
							"^adunit.*$": regexCfg,
						},
					},
					Source: "web",
				},
				h: 1, w: 1, tagid: "adunit123", div: "div",
			},
			setup: func(cache *SlotSelectionCache, rCtx models.RequestCtx) *adunitconfig.AdConfig {
				cfg, _, _, _ := cache.selectSlot(rCtx, 250, 300, "adunit123", "div", rCtx.Source)
				return cfg
			},
			want: want{
				config:       regexCfg,
				slotName:     "adunit123",
				isRegex:      true,
				matchedRegex: "^adunit.*$",
				cacheLen:     ptrutil.ToPtr(1),
				sameAsWarmed: true,
			},
		},
		{
			name: "exact_match_preferred_over_regex",
			args: args{
				rCtx: models.RequestCtx{
					AdUnitConfig: &adunitconfig.AdUnitConfig{
						ConfigPattern: "_AU_",
						Regex:         true,
						Config: map[string]*adunitconfig.AdConfig{
							"adunit":     auCfg,
							"^adunit.*$": regexCfg,
						},
					},
					Source: "web",
				},
				h: 250, w: 300, tagid: "adunit", div: "div",
			},
			want: want{config: auCfg, slotName: "adunit", isRegex: false, matchedRegex: "", cacheLen: ptrutil.ToPtr(1)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cache *SlotSelectionCache
			if !tt.args.nilCache {
				cache = &SlotSelectionCache{}
			}

			var warmed *adunitconfig.AdConfig
			if tt.setup != nil {
				warmed = tt.setup(cache, tt.args.rCtx)
			}

			gotCfg, gotName, gotIsRegex, gotMatchedRegex := cache.selectSlot(
				tt.args.rCtx, tt.args.h, tt.args.w, tt.args.tagid, tt.args.div, tt.args.rCtx.Source,
			)
			assert.Equal(t, tt.want.config, gotCfg)
			assert.Equal(t, tt.want.slotName, gotName)
			assert.Equal(t, tt.want.isRegex, gotIsRegex)
			assert.Equal(t, tt.want.matchedRegex, gotMatchedRegex)
			if tt.want.sameAsWarmed {
				assert.Same(t, warmed, gotCfg)
			}
			if tt.want.cacheLen != nil {
				assert.Len(t, cache.results, *tt.want.cacheLen)
			}
		})
	}
}

func TestSlotSelectionCache_OverlappingRegexReusesFirstMatch(t *testing.T) {
	broadCfg := &adunitconfig.AdConfig{Banner: &adunitconfig.Banner{Enabled: ptrutil.ToPtr(true)}}
	homeCfg := &adunitconfig.AdConfig{Video: &adunitconfig.Video{Enabled: ptrutil.ToPtr(true)}}
	overlapping := map[string]*adunitconfig.AdConfig{
		"^slot-":      broadCfg,
		"^slot-home$": homeCfg,
	}
	rCtxFor := func() models.RequestCtx {
		return models.RequestCtx{
			AdUnitConfig: &adunitconfig.AdUnitConfig{
				ConfigPattern: "_AU_",
				Regex:         true,
				Config:        overlapping,
			},
			Source: "web",
		}
	}

	type args struct {
		h, w  int64
		tagid string
		div   string
	}
	type want struct {
		slotName string
		isRegex  bool
		cacheLen int
	}
	type warmed struct {
		cfg          *adunitconfig.AdConfig
		matchedRegex string
	}
	tests := []struct {
		name  string
		args  args
		setup func(cache *SlotSelectionCache, rCtx models.RequestCtx) warmed
		want  want
	}{
		{
			name: "first_media_lookup_picks_one_overlapping_regex",
			args: args{h: 250, w: 300, tagid: "slot-home", div: "div"},
			want: want{slotName: "slot-home", isRegex: true, cacheLen: 1},
		},
		{
			name: "native_1x1_reuses_first_media_regex_choice",
			args: args{h: 1, w: 1, tagid: "slot-home", div: "div"},
			setup: func(cache *SlotSelectionCache, rCtx models.RequestCtx) warmed {
				cfg, _, _, matched := cache.selectSlot(rCtx, 250, 300, "slot-home", "div", rCtx.Source)
				return warmed{cfg: cfg, matchedRegex: matched}
			},
			want: want{slotName: "slot-home", isRegex: true, cacheLen: 1},
		},
		{
			name: "another_banner_size_reuses_same_pinned_regex_choice",
			args: args{h: 90, w: 728, tagid: "slot-home", div: "div"},
			setup: func(cache *SlotSelectionCache, rCtx models.RequestCtx) warmed {
				cfg, _, _, matched := cache.selectSlot(rCtx, 250, 300, "slot-home", "div", rCtx.Source)
				return warmed{cfg: cfg, matchedRegex: matched}
			},
			want: want{slotName: "slot-home", isRegex: true, cacheLen: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache := &SlotSelectionCache{}
			rCtx := rCtxFor()

			var warm warmed
			if tt.setup != nil {
				warm = tt.setup(cache, rCtx)
			}

			gotCfg, gotName, gotIsRegex, gotMatched := cache.selectSlot(
				rCtx, tt.args.h, tt.args.w, tt.args.tagid, tt.args.div, rCtx.Source,
			)
			assert.Equal(t, tt.want.slotName, gotName)
			assert.Equal(t, tt.want.isRegex, gotIsRegex)
			assert.Contains(t, []string{"^slot-", "^slot-home$"}, gotMatched)
			assert.Contains(t, []*adunitconfig.AdConfig{broadCfg, homeCfg}, gotCfg)
			assert.Len(t, cache.results, tt.want.cacheLen)
			if tt.setup != nil {
				assert.Equal(t, warm.matchedRegex, gotMatched)
				assert.Same(t, warm.cfg, gotCfg)
			}
		})
	}
}

func TestSlotSelectionCacheKey(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		h, w    int64
		want    [2]int64
	}{
		{name: "AU_ignores_size", pattern: "_AU_", h: 250, w: 300, want: [2]int64{0, 0}},
		{name: "DIV_ignores_size", pattern: "_DIV_", h: 250, w: 300, want: [2]int64{0, 0}},
		{name: "empty_pattern_ignores_size", pattern: "", h: 90, w: 728, want: [2]int64{0, 0}},
		{name: "AU_W_x_H_uses_size", pattern: "_AU_@_W_x_H_", h: 250, w: 300, want: [2]int64{250, 300}},
		{name: "DIV_W_x_H_uses_size", pattern: "_DIV_@_W_x_H_", h: 90, w: 728, want: [2]int64{90, 728}},
		{name: "substring_W_x_H_anywhere_uses_size", pattern: "prefix_W_x_H_suffix", h: 1, w: 1, want: [2]int64{1, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, slotSelectionCacheKey(tt.pattern, tt.h, tt.w))
		})
	}
}
