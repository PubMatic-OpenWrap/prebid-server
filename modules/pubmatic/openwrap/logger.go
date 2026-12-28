package openwrap

import (
	"encoding/json"
	"fmt"

	"github.com/prebid/openrtb/v20/openrtb2"
	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/models"
	"github.com/prebid/prebid-server/v4/modules/pubmatic/openwrap/ortb"
)

func getIncomingSlots(imp openrtb2.Imp, videoAdUnitCtx models.AdUnitCtx) []string {
	sizes := map[string]struct{}{}
	if imp.Banner == nil && imp.Video == nil && imp.Native != nil {
		return []string{"1x1"}
	}
	if imp.Banner != nil {
		if imp.Banner.W != nil && imp.Banner.H != nil {
			sizes[fmt.Sprintf("%dx%d", *imp.Banner.W, *imp.Banner.H)] = struct{}{}
		}

		for _, format := range imp.Banner.Format {
			sizes[fmt.Sprintf("%dx%d", format.W, format.H)] = struct{}{}
		}
	}

	videoSlotEnabled := true
	if videoAdUnitCtx.AppliedSlotAdUnitConfig != nil && videoAdUnitCtx.AppliedSlotAdUnitConfig.Video != nil &&
		videoAdUnitCtx.AppliedSlotAdUnitConfig.Video.Enabled != nil && !*videoAdUnitCtx.AppliedSlotAdUnitConfig.Video.Enabled {
		videoSlotEnabled = false
	}

	if imp.Video != nil && videoSlotEnabled {
		if imp.Video.W != nil && imp.Video.H != nil {
			sizes[fmt.Sprintf("%dx%d", *imp.Video.W, *imp.Video.H)] = struct{}{}
		} else if videoAdUnitCtx.AppliedSlotAdUnitConfig != nil && videoAdUnitCtx.AppliedSlotAdUnitConfig.Video != nil &&
			videoAdUnitCtx.AppliedSlotAdUnitConfig.Video.Config != nil &&
			videoAdUnitCtx.AppliedSlotAdUnitConfig.Video.Config.W != nil && videoAdUnitCtx.AppliedSlotAdUnitConfig.Video.Config.H != nil {
			sizes[fmt.Sprintf("%dx%d", *videoAdUnitCtx.AppliedSlotAdUnitConfig.Video.Config.W, *videoAdUnitCtx.AppliedSlotAdUnitConfig.Video.Config.H)] = struct{}{}
		} else {
			sizes[fmt.Sprintf("%dx%d", 0, 0)] = struct{}{}
		}
	}

	var s []string
	for k := range sizes {
		s = append(s, k)
	}
	return s
}

func getDefaultImpBidCtx(request openrtb2.BidRequest) map[string]models.ImpCtx {
	impBidCtx := make(map[string]models.ImpCtx)
	for _, imp := range request.Imp {
		impExt := &models.ImpExtension{}
		json.Unmarshal(imp.Ext, impExt)

		impBidCtx[imp.ID] = models.ImpCtx{
			IncomingSlots:     getIncomingSlots(imp, models.AdUnitCtx{}),
			AdUnitName:        getAdunitName(imp.TagID, impExt),
			SlotName:          getSlotName(imp.TagID, impExt),
			IsRewardInventory: impExt.Reward,
			Instl:             imp.Instl,
			IsAppOpenAd:       impExt.IsAppOpenAd,
			IsBanner:          imp.Banner != nil,
			Banner:            ortb.DeepCopyImpBanner(imp.Banner),
			Video:             imp.Video,
			Native:            imp.Native,
		}
	}
	return impBidCtx
}

func updateIncomingSlotsWithFormat(incomingSlots []string, format []openrtb2.Format) []string {
	if len(format) == 0 {
		return incomingSlots
	}

	sizes := make(map[string]struct{})
	for _, size := range incomingSlots {
		sizes[size] = struct{}{}
	}

	// Add new sizes from format
	for _, f := range format {
		sizes[fmt.Sprintf("%dx%d", f.W, f.H)] = struct{}{}
	}

	updatedSlots := make([]string, 0, len(sizes))
	for k := range sizes {
		updatedSlots = append(updatedSlots, k)
	}
	return updatedSlots
}
