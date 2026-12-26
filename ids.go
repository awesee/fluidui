package main

// Widget IDs are declared here so a typo fails to compile rather than finding
// nothing. IDs are unique within the window and may not be empty or begin with @.
const (
	// Pages, in sidebar order.
	pageOverview = "overview"
	pageControls = "controls"
	pageForms    = "forms"
	pageLists    = "lists"
	pageState    = "state"
	pageCharts   = "charts"
	pageMotion   = "motion"
	pageLook     = "look"
)

const (
	// Window shell.
	rootID            = "root"
	mainID            = "main"
	sidebarID         = "nav"
	sidebarFooterID   = "nav-footer"
	brandID           = "brand"
	brandLogoID       = "brand-logo"
	themeSwitchID     = "theme-switch"
	reducedSwitchID   = "reduced-motion-switch"
	pagesID           = "pages"
	toasterID         = "toaster"
	pageContentSuffix = "-content"
	pageScrollSuffix  = "-scroll"
)

const (
	// Overview.
	overviewHeroID     = "overview-hero"
	overviewStartID    = "overview-start"
	overviewLikeID     = "overview-like"
	overviewLikesID    = "overview-likes"
	overviewStatsID    = "overview-stats"
	overviewFeaturesID = "overview-features"
	overviewLinksID    = "overview-links"
)

const (
	// Controls.
	controlsActionsID     = "controls-actions"
	controlsLastID        = "controls-last"
	controlsButtonsID     = "controls-buttons"
	btnPrimaryID          = "btn-primary"
	btnSaveID             = "btn-save"
	btnBellID             = "btn-bell"
	controlsInputsID      = "controls-inputs"
	controlsNameID        = "controls-name"
	controlsBioID         = "controls-bio"
	controlsGreetingID    = "controls-greeting"
	controlsPickersID     = "controls-pickers"
	controlsCityID        = "controls-city"
	controlsNotifyID      = "controls-notify"
	controlsAutosaveID    = "controls-autosave"
	controlsLiveID        = "controls-live"
	controlsPlanID        = "controls-plan"
	controlsPlanTextID    = "controls-plan-text"
	controlsRangeID       = "controls-range"
	controlsSliderID      = "controls-slider"
	controlsPercentID     = "controls-percent"
	controlsProgressID    = "controls-progress"
	controlsDensityID     = "controls-density"
	controlsDensityTextID = "controls-density-text"
	controlsTabsID        = "controls-tabs"
	controlsFeedbackID    = "controls-feedback"
	controlsAvatarsID     = "controls-avatars"
)

const (
	// Forms.
	formCardID         = "form-card"
	formID             = "signup-form"
	formResetID        = "form-reset"
	formSubmitID       = "form-submit"
	formNameFieldID    = "form-name-field"
	formNameInputID    = "form-name"
	formEmailFieldID   = "form-email-field"
	formEmailInputID   = "form-email"
	formRoleFieldID    = "form-role-field"
	formRoleSelectID   = "form-role"
	formBioFieldID     = "form-bio-field"
	formBioInputID     = "form-bio"
	formAgreeCheckID   = "form-agree"
	formPreviewID      = "form-preview"
	formPreviewNameID  = "form-preview-name"
	formPreviewEmailID = "form-preview-email"
	formPreviewRoleID  = "form-preview-role"
	formPreviewBioID   = "form-preview-bio"
	formStatusID       = "form-status"
	formSavedCountID   = "form-saved-count"
	formNotesID        = "form-notes"
)

const (
	// Lists and tables.
	listCardID      = "list-card"
	tableCardID     = "table-card"
	detailCardID    = "detail-card"
	listSearchID    = "list-search"
	listAddID       = "list-add"
	listRemoveID    = "list-remove"
	listWidgetID    = "product-list"
	tableWidgetID   = "product-table"
	detailNameID    = "detail-name"
	detailMetaID    = "detail-meta"
	detailStockID   = "detail-stock"
	detailRestockID = "detail-restock"
)

const (
	// State, jobs, toasts and overlays.
	counterCardID   = "counter-card"
	counterValueID  = "counter-value"
	counterParityID = "counter-parity"
	counterIncID    = "counter-inc"
	counterDecID    = "counter-dec"
	counterResetID  = "counter-reset"
	jobCardID       = "job-card"
	jobProgressID   = "job-progress"
	jobStatusID     = "job-status"
	jobStartID      = "job-start"
	jobCancelID     = "job-cancel"
	notifyCardID    = "notify-card"
	toastSuccessID  = "toast-success"
	toastErrorID    = "toast-error"
	toastActionID   = "toast-action"
	failActionID    = "fail-action"
	dialogCardID    = "dialog-card"
	dialogOpenID    = "dialog-open"
	dialogID        = "display-dialog"
	dialogInputID   = "dialog-input"
	dialogSaveID    = "dialog-save"
	dialogCancelID  = "dialog-cancel"
	alertOpenID     = "alert-open"
	alertID         = "delete-alert"
	alertCancelID   = "alert-cancel"
	alertConfirmID  = "alert-confirm"
	sheetOpenID     = "sheet-open"
	sheetID         = "filter-sheet"
	sheetApplyID    = "sheet-apply"
	stateAppliedID  = "state-applied"
)

const (
	// Charts.
	chartBarID   = "chart-bar"
	chartAreaID  = "chart-area"
	chartDonutID = "chart-donut"
)

const (
	// Motion.
	motionPresetTileID     = "motion-preset-tile"
	motionPresetStageID    = "motion-preset-stage"
	motionPresetButtonsID  = "motion-preset-buttons"
	motionPresetSelectID   = "motion-preset-select"
	motionPresenceTileID   = "motion-presence-tile"
	motionHoverTileID      = "motion-hover-tile"
	motionPresenceToggleID = "motion-presence-toggle"
	motionEffectTileID     = "motion-effect-tile"
	motionEffectButtonsID  = "motion-effect-buttons"
	motionTextID           = "motion-text"
	motionReplayID         = "motion-replay"
	motionStatusID         = "motion-status"
)

const (
	// Look and feel.
	lookPaletteID    = "look-palette"
	lookGradientsID  = "look-gradients"
	lookSurfacesID   = "look-surfaces"
	lookTypographyID = "look-typography"
	lookThemeCardID  = "look-theme"
)
