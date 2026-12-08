package adunitconfig

import (
	"strings"

	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/models"
	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/models/adunitconfig"
)

// SlotSelectionCache deduplicates selectSlot calls for a single impression across
// banner/video/native updaters. Size-independent config patterns share one result.
//
// Overlapping regex rules: getRegexMatch returns the first match from an unordered
// Config map, so which rule wins can vary across independent selectSlot calls.
// Caching intentionally reuses that first choice for later media lookups on the
// same impression (e.g. ^slot- vs ^slot-home$ both matching "slot-home") so
// banner/video/native see the same AdConfig rather than re-rolling the map walk.
type SlotSelectionCache struct {
	results map[[2]int64]slotSelection
}

type slotSelection struct {
	config       *adunitconfig.AdConfig
	slotName     string
	isRegex      bool
	matchedRegex string
}

func (c *SlotSelectionCache) selectSlot(rCtx models.RequestCtx, h, w int64, tagid, div, source string) (
	slotAdUnitConfig *adunitconfig.AdConfig, slotName string, isRegex bool, matchedRegex string) {
	if c == nil {
		return selectSlot(rCtx, h, w, tagid, div, source)
	}
	if c.results == nil {
		c.results = make(map[[2]int64]slotSelection, 3)
	}
	key := slotSelectionCacheKey(rCtx.AdUnitConfig.ConfigPattern, h, w)
	if sel, ok := c.results[key]; ok {
		return sel.config, sel.slotName, sel.isRegex, sel.matchedRegex
	}
	slotAdUnitConfig, slotName, isRegex, matchedRegex = selectSlot(rCtx, h, w, tagid, div, source)
	c.results[key] = slotSelection{
		config:       slotAdUnitConfig,
		slotName:     slotName,
		isRegex:      isRegex,
		matchedRegex: matchedRegex,
	}
	return slotAdUnitConfig, slotName, isRegex, matchedRegex
}

func slotSelectionCacheKey(pattern string, h, w int64) [2]int64 {
	if !strings.Contains(pattern, "W_x_H") {
		return [2]int64{0, 0}
	}
	return [2]int64{h, w}
}
