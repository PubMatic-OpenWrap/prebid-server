package models

const (
	// Ids match wrapper_ad_unit_format. Analytics looks up the display name.
	AdPlacementBanner       = 1
	AdPlacementMREC         = 2
	AdPlacementInterstitial = 3
	AdPlacementRewarded     = 4
	AdPlacementNative       = 5
	AdPlacementAppOpenAds   = 6

	adPlacementMRECWidth  int64 = 300
	adPlacementMRECHeight int64 = 250
)

// GetAdPlacementType derives the slot placement id from the impression context.
// First match wins. Zero means apt should be omitted.
func GetAdPlacementType(impCtx ImpCtx) int {
	if impCtx.IsAppOpenAd == 1 {
		return AdPlacementAppOpenAds
	}
	if impCtx.IsRewardInventory != nil && *impCtx.IsRewardInventory == 1 {
		return AdPlacementRewarded
	}
	if impCtx.Instl == 1 {
		return AdPlacementInterstitial
	}
	if impCtx.Native != nil {
		return AdPlacementNative
	}
	if isAdPlacementMREC(impCtx) {
		return AdPlacementMREC
	}
	if impCtx.Banner != nil || impCtx.IsBanner {
		return AdPlacementBanner
	}
	return 0
}

func isAdPlacementMREC(impCtx ImpCtx) bool {
	if impCtx.Banner != nil {
		if isAdPlacementSize(impCtx.Banner.W, impCtx.Banner.H) {
			return true
		}
		for _, format := range impCtx.Banner.Format {
			if format.W == adPlacementMRECWidth && format.H == adPlacementMRECHeight {
				return true
			}
		}
	}
	if impCtx.Video != nil && isAdPlacementSize(impCtx.Video.W, impCtx.Video.H) {
		return true
	}
	return false
}

func isAdPlacementSize(w, h *int64) bool {
	return w != nil && h != nil && *w == adPlacementMRECWidth && *h == adPlacementMRECHeight
}
