package view

import (
	"time"

	"nurtur/internal/changelog"
	"nurtur/internal/feed"
)

// PageData is the single view model used by the dashboard, fragments, and
// out-of-band updates. Building it is cheap: a handful of small queries.
type PageData struct {
	Nonce           string
	Version         string
	BabyName        string
	BabyAge         string
	BabyGenderLabel string
	// MascotName is the character shown in the header and empty states. Empty
	// falls back to Pip when rendered.
	MascotName string
	Greeting   string
	TodayLabel string
	Now        time.Time
	Location   *time.Location

	// View selects the page body inside layout.html: "" or "dashboard",
	// "timeline", "album", "settings".
	View string

	Active *ActiveView
	Last   *LastView
	Status StatusView
	Sleep  SleepView
	Today  TodaySummary
	Events []EventRow

	Timeline      *TimelinePageView
	TimelineDay   *TimelineDay // set when a timeline mutation refreshes one day header
	Settings      *SettingsView
	Album         *AlbumPageView
	AlbumEdit     *AlbumEditView
	AlbumCalendar *AlbumCalendarView
	Insights      *InsightsView
	Row           *EventRow

	// DeletedKey is the DOM id suffix for a deleted timeline row's placeholder.
	DeletedKey string

	// CSRF is set only when the optional passcode gate is enabled.
	CSRF        string
	AuthEnabled bool
	DemoMode    bool

	// FeedAlertMinutes is the nursing ping threshold. Zero disables it.
	FeedAlertMinutes int

	// Login page state.
	AuthMode      string // chooser, login, signup
	AccountLogin  bool   // username/password form rather than the legacy passcode
	SignupOpen    bool
	LoginError    string
	SignupError   string
	Username      string
	BabyBirthDate string
	BabyGender    string
	MaxBirthDate  string
	ProfileError  string
	Next          string

	// Invite state for the signup form. A valid invite replaces the shared
	// secret key for one account creation.
	InviteToken string
	InviteValid bool
	InviteLabel string
	InviteError string

	Toast     *Toast
	Edit      *EditView
	EditOpen  bool
	Sheet     string
	SheetOpen bool

	NursingSheet *NursingSheetView
	DiaperSheet  *DiaperSheetView
	DiaperEdit   *DiaperEditView
	SleepSheet   *SleepSheetView
	SleepEdit    *SleepEditView
	BottleSheet  *BottleSheetView
	BottleEdit   *BottleEditView
	PumpSheet    *PumpSheetView
	PumpEdit     *PumpEditView
	SolidSheet   *SolidSheetView
	SolidEdit    *SolidEditView
	GrowthSheet  *GrowthSheetView
	GrowthEdit   *GrowthEditView
	PeriodSheet  *PeriodSheetView
	PeriodEdit   *PeriodEditView

	NextSide string // "left" or "right" recommended next nursing side
	Trackers TrackerSettings

	// TimerOOB adds hx-swap-oob when the timer is a companion fragment rather
	// than the primary response target.
	TimerOOB bool

	// Path is the current request URI, used by forms that return to the page
	// they were submitted from.
	Path string

	// Releases holds the notes rendered by the changelog page or update sheet.
	// ChangelogOpen is set when the running version is newer than the version
	// this account last read.
	Releases      []changelog.Release
	ChangelogOpen bool
}

// ActiveView is the running feed shown in the dock and header badge.
type ActiveView struct {
	ID            int64
	Side          feed.Side
	SideTitle     string
	Opposite      feed.Side
	OppositeTitle string
	// StartedAt is the reference the client ticks from. It can predate the
	// open segment so Elapsed counts every stretch already nursed on this side
	// during this feed, not only the latest one.
	StartedAt    time.Time
	ServerNow    time.Time
	Elapsed      time.Duration
	TotalElapsed time.Duration
	SplitLabel   string
	Paused       bool
}

// LastView is the most recent completed feed.
type LastView struct {
	SideTitle string
	Since     time.Time
	Elapsed   time.Duration
}

// StatusView is the three-card strip at the top of the dashboard.
type StatusView struct {
	Nursing StatusCard
	Diaper  StatusCard
	Sleep   StatusCard
}

// StatusCard is one glanceable card. ValueSince is set when the value should
// keep ticking client-side; ValueMode is "ago" or "duration".
type StatusCard struct {
	Kind           string
	Label          string
	Value          string
	ValueSince     time.Time
	ValueMode      string
	Detail         string
	Secondary      string
	SecondaryValue string
	SecondarySince *time.Time
	SecondaryMode  string
	HasData        bool
	Active         bool
	Tone           string
	Icon           string
	Href           string
}

// SleepView backs the dock's sleep pill.
type SleepView struct {
	Active    bool
	ID        int64
	StartedAt time.Time
	ServerNow time.Time
	Elapsed   time.Duration
}

// TodaySummary is the compact strip above today's events.
type TodaySummary struct {
	Feeds       FeedSummary
	DiaperLabel string
	SleepLabel  string
	IntakeLabel string
	HasEvents   bool
}

// FeedSummary is the daily breastfeeding breakdown: how many feeds, how long
// in total, and how long on each side. CountLabel carries the pluralised count
// for accessible copy.
type FeedSummary struct {
	Count      int
	CountLabel string
	TotalLabel string
	LeftLabel  string
	RightLabel string
	HasFeeds   bool
}

// EventRow is one entry in today's unified list or the full timeline.
type EventRow struct {
	Kind         string // feed, diaper, sleep
	ID           int64
	Anchor       time.Time
	TimeLabel    string
	Title        string
	Detail       string
	Active       bool
	Paused       bool
	Icon         string
	EditURL      string
	EditTarget   string
	DeleteURL    string
	DeleteTarget string
	ActionLabel  string
	KindClass    string

	// Timeline rows are deleted in place and can be restored into the same
	// spot during the undo window.
	Timeline  bool
	RowID     string
	DeleteKey string
	DayKey    string
}

// TimelinePageView is one page of the unified history, grouped by local day.
type TimelinePageView struct {
	Days       []TimelineDay
	HasDays    bool
	HasToday   bool
	HasMore    bool
	NextCursor string
	Count      int
}

// TimelineDay is one local-date group with its own summary.
type TimelineDay struct {
	Key   string
	Label string
	Meta  string
	Feeds FeedSummary
	Rows  []EventRow
}

// AlbumPageView is one page of photos, grouped by the local day each photo was
// taken. HasDays is false when the account has no photos yet.
type AlbumPageView struct {
	Days        []AlbumDay
	HasDays     bool
	HasMore     bool
	NextCursor  string
	Count       int
	Filter      string
	ActiveTag   string
	Tags        []string
	TagPresets  []string
	CaptionMax  int
	HasFilters  bool
	FilterQuery string
}

// AlbumDay is one local-date group in the album. Label is the calm relative
// name (Today, Yesterday, weekday); DateLabel is the full local date shown
// beside it.
type AlbumDay struct {
	Key       string
	Label     string
	DateLabel string
	Start     time.Time
	Rows      []AlbumRow
}

// AlbumRow is one photo tile. URLs are Nurtur routes, never object keys.
// AspectRatio is "portrait", "landscape", or "square" and drives the stable
// frame shape before the thumbnail finishes loading.
type AlbumRow struct {
	ID            int64
	TakenAt       time.Time
	TimeLabel     string
	FullLabel     string
	Alt           string
	ThumbURL      string
	FullURL       string
	Width         int
	Height        int
	AspectRatio   string
	Caption       string
	Favorite      bool
	Tag           string
	Tags          []string
	FirstTag      string
	ExtraTagCount int
	LocationLabel string
	LocationURL   string
	AgeLabel      string
	RecapLabel    string
}

// AlbumEditView backs the date and caption sheet.
type AlbumEditView struct {
	ID          int64
	TimeInput   string
	Caption     string
	CaptionMax  int
	Favorite    bool
	Tag         string
	TagMax      int
	TagPresets  []string
	ActiveTags  map[string]bool
	Location    string
	LocationMax int
	LocationErr string
	FullLabel   string
	TimeErr     string
	CaptionErr  string
	TagErr      string
}

// AlbumCalendarDay is one cell in the Telegram-style album date picker.
type AlbumCalendarDay struct {
	DayNumber  int
	InMonth    bool
	IsToday    bool
	HasPhoto   bool
	PhotoCount int
	ThumbURL   string
	JumpURL    string
	Title      string
}

// AlbumCalendarView backs the /album/calendar date-picker sheet.
type AlbumCalendarView struct {
	MonthISO    string
	MonthLabel  string
	PrevMonth   string
	NextMonth   string
	FilterQuery string
	Weeks       [][]AlbumCalendarDay
}

// SettingsView backs the settings page.
type SettingsView struct {
	BabyName    string
	BabyErr     string
	Timezone    string
	DBPath      string
	DBSize      string
	Version     string
	AuthEnabled bool
	NightStart  string
	NightEnd    string
	NightErr    string

	Mascot    string
	MascotErr string

	FeedAlertMinutes int
	FeedAlertErr     string

	FeedingMode  string // "direct", "hybrid", "exclusive_pump"
	TrackBottles bool
	TrackPumps   bool
	TrackSolids  bool
	TrackPeriods bool
	VolumeUnit   string
	TrackersErr  string

	SyncMode   string
	SyncStatus string
	SyncDetail string
	LastPush   string
	LastPull   string
	Pending    string
	Degraded   bool
	ThemeNote  string

	PhotoCount       int
	PhotoExportParts []PhotoExportPart
}

// PhotoExportPart describes one <100 MB ZIP archive slice of album photos.
type PhotoExportPart struct {
	Number    int
	Total     int
	Count     int
	SizeLabel string
	URL       string
}

// Toast is a transient mutation result. An action turns it into a quick
// follow-up ("Add details", "Undo").
type Toast struct {
	Message      string
	Kind         string // success, info, warn, error
	ActionLabel  string
	ActionURL    string
	ActionMethod string // get (default) or post
	ActionTarget string
	DurationMS   int
}

// EditView backs the quick-fix / manual feed edit dialog.
type EditView struct {
	ID           int64
	Active       bool
	Paused       bool
	Title        string
	SideTitle    string
	StartInput   string
	EndInput     string
	LeftMinutes  int
	RightMinutes int

	StartErr  string
	EndErr    string
	LeftErr   string
	RightErr  string
	TotalsErr string
}

// ChipOption is one selectable detail in a sheet.
type ChipOption struct {
	Value    string
	Label    string
	Selected bool
}

// DiaperRow is a compact diaper entry in the diaper sheet.
type DiaperRow struct {
	ID        int64
	TimeLabel string
	Title     string
	Detail    string
	EditURL   string
}

// DiaperSheetView backs the diaper action sheet.
type DiaperSheetView struct {
	Recent     []DiaperRow
	HasWet     bool
	WetSince   time.Time
	DirtySince time.Time
	HasDirty   bool
	LastWet    string
	LastDirty  string
	ServerNow  time.Time
}

// DiaperEditView backs the optional details form.
type DiaperEditView struct {
	ID            int64
	KindTitle     string
	TimeInput     string
	Color         string
	Consistency   string
	Notes         string
	Colors        []ChipOption
	Consistencies []ChipOption
	TimeErr       string
	ColorErr      string
	ConsistErr    string
	NotesErr      string
}

// SleepRow is a compact sleep entry in the sleep sheet.
type SleepRow struct {
	ID        int64
	TimeLabel string
	Title     string
	Detail    string
	Active    bool
	EditURL   string
}

// SleepSheetView backs the sleep action sheet.
type SleepSheetView struct {
	Active     bool
	ID         int64
	StartedAt  time.Time
	ServerNow  time.Time
	Elapsed    time.Duration
	StartInput string
	EndInput   string
	StartErr   string
	EndErr     string
	NotesErr   string
	Recent     []SleepRow
	HasRecent  bool
	DayLabel   string
	NightLabel string
	TotalLabel string
}

// SleepEditView backs the sleep correction dialog.
type SleepEditView struct {
	ID         int64
	Active     bool
	StartInput string
	EndInput   string
	Notes      string
	StartErr   string
	EndErr     string
	NotesErr   string
}

// NursingSheetView backs the nursing action sheet.
type NursingSheetView struct {
	Active        bool
	Paused        bool
	ID            int64
	SideTitle     string
	OppositeTitle string
	StartedAt     time.Time
	ServerNow     time.Time
	Elapsed       time.Duration
	HasLast       bool
	LastSide      string
	LastAgo       string
}

// BottlePreset is one quick-tap volume button in the dock.
type BottlePreset struct {
	AmountML int
	Label    string
}

// TrackerSettings holds per-account opt-in growing-baby trackers.
type TrackerSettings struct {
	FeedingMode   string // "direct", "hybrid", "exclusive_pump"
	Bottles       bool
	Pumps         bool
	Solids        bool
	Periods       bool
	ShowHybrid    bool   // true when FeedingMode is hybrid or exclusive_pump
	VolumeUnit    string // "ml" or "oz"
	BottlePresets []BottlePreset
}

// BottleSheetView backs the bottle create sheet.
type BottleSheetView struct {
	MilkType   string
	Amount     string
	Unit       string
	TimeInput  string
	Notes      string
	Error      string
	ErrorField string
}

// BottleEditView backs the bottle edit sheet.
type BottleEditView struct {
	ID         int64
	MilkType   string
	Amount     string
	Unit       string
	TimeInput  string
	Notes      string
	Error      string
	ErrorField string
}

// PumpSheetView backs the pump create sheet.
type PumpSheetView struct {
	Side       string
	Amount     string
	Unit       string
	Duration   string
	TimeInput  string
	Notes      string
	Error      string
	ErrorField string
}

// PumpEditView backs the pump edit sheet.
type PumpEditView struct {
	ID         int64
	Side       string
	Amount     string
	Unit       string
	Duration   string
	TimeInput  string
	Notes      string
	Error      string
	ErrorField string
}

// SolidSheetView backs the solid meal create sheet.
type SolidSheetView struct {
	Food       string
	Portion    string
	Reaction   string
	TimeInput  string
	Notes      string
	Error      string
	ErrorField string
}

// SolidEditView backs the solid meal edit sheet.
type SolidEditView struct {
	ID         int64
	Food       string
	Portion    string
	Reaction   string
	TimeInput  string
	Notes      string
	Error      string
	ErrorField string
}

// GrowthSheetView backs the growth measurement creation sheet.
type GrowthSheetView struct {
	Unit        string
	WeightInput string
	HeightInput string
	HeadInput   string
	TimeInput   string
	Notes       string
	Error       string
	ErrorField  string
}

// GrowthEditView backs the growth measurement edit sheet.
type GrowthEditView struct {
	ID          int64
	Unit        string
	WeightInput string
	HeightInput string
	HeadInput   string
	TimeInput   string
	Notes       string
	Error       string
	ErrorField  string
}

// AdminPageData backs the standalone admin screen. The admin is not a
// household account, so this deliberately does not reuse PageData.
type AdminPageData struct {
	Nonce   string
	Version string
	CSRF    string

	Notice string
	Error  string
	Next   string

	// NewInviteURL is set only on the render immediately after generating a
	// link. It is the only time the full token exists outside the invitee's URL.
	NewInviteURL string

	Invites         []AdminInviteRow
	Accounts        []AdminAccountRow
	DeletedAccounts []AdminAccountRow
}

// AdminInviteRow is one invite in the admin table. Labels are preformatted in
// the server timezone so the template stays logic-free.
type AdminInviteRow struct {
	ID           int64
	Label        string
	CreatedLabel string
	ExpiresLabel string
	Status       string
	StatusTone   string
	Active       bool
}

// AdminAccountRow is one household account in the admin list.
type AdminAccountRow struct {
	ID           int64
	Username     string
	CreatedLabel string
	DeletedLabel string
	PurgeLabel   string
}

// InsightsView backs the /insights analytics tab.
type InsightsView struct {
	ViewMode      string // "baby" or "mother"
	BabyLabel     string
	RangeDays     int
	RangeLabel    string
	GrowthMetric  string
	CalendarMonth string // YYYY-MM

	Growth   GrowthInsightsView
	Feeding  FeedingInsightsView
	Sleep    SleepInsightsView
	Pattern  PatternStripView
	Diapers  DiaperInsightsView
	Solids   *SolidsInsightsView
	Period   *PeriodInsightsView
	Snapshot SnapshotInsightsView
}

// ChartPoint is one plotted point on an SVG line chart.
type ChartPoint struct {
	X        float64
	Y        float64
	TipTitle string
	TipValue string
	TipSub   string
}

// ChartTick is one axis label on an SVG chart.
type ChartTick struct {
	Pos   float64
	Label string
}

// LineChart holds precomputed SVG coordinates for a line chart with optional WHO bands.
type LineChart struct {
	Width           int
	Height          int
	PlotLeft        float64
	PlotRight       float64
	PlotTop         float64
	PlotBottom      float64
	HasWHO          bool
	BandOuterPoints string
	BandInnerPoints string
	MedianPoints    string
	LinePoints      string
	AreaPoints      string
	Points          []ChartPoint
	YTicks          []ChartTick
	XTicks          []ChartTick
}

// ChartBar is one daily bar (optionally stacked with primary + secondary segments).
type ChartBar struct {
	X           float64
	Width       float64
	PrimaryY    float64
	PrimaryH    float64
	SecondaryY  float64
	SecondaryH  float64
	Label       string
	ShowLabel   bool
	TipTitle    string
	TipValue    string
	IsPeriodDay bool
}

// BarChart holds precomputed SVG coordinates for a daily bar chart.
type BarChart struct {
	Width           int
	Height          int
	PlotLeft        float64
	PlotRight       float64
	PlotTop         float64
	PlotBottom      float64
	Bars            []ChartBar
	HasAvg          bool
	AvgY            float64
	AvgLabel        string
	YTicks          []ChartTick
	PrimaryLegend   string
	SecondaryLegend string
	HasSecondary    bool
	HasPeriodDays   bool
}

// GrowthInsightsView backs the growth progression card with WHO percentiles.
type GrowthInsightsView struct {
	Metric          string
	MetricLabel     string
	UnitLabel       string
	Count           int
	HasData         bool
	LatestValue     string
	LatestDate      string
	DeltaLabel      string
	PercentileLabel string
	WHONote         string
	Chart           LineChart
}

// FeedingInsightsView backs milk consumption, nursing, and pumping analytics.
type FeedingInsightsView struct {
	HasBottles      bool
	HasFeeds        bool
	HasPumps        bool
	ShowPumps       bool
	AvgMilkPerDay   string
	MilkSplitLabel  string
	AvgFeedsPerDay  string
	AvgFeedDuration string
	AvgNursePerDay  string
	LeftPct         int
	LeftBarW        float64
	RightPct        int
	HasBalance      bool
	AvgPumpPerDay   string
	NetPumpLabel    string
	MilkChart       *BarChart
	NurseChart      *BarChart
	PumpChart       *BarChart
}

// SleepInsightsView backs sleep duration, day/night split, and longest stretch.
type SleepInsightsView struct {
	HasData        bool
	AvgTotalPerDay string
	AvgNightPerDay string
	AvgDayPerDay   string
	LongestStretch string
	LongestDate    string
	AvgWakeWindow  string
	Chart          BarChart
}

// PatternBlock is a horizontal interval within a 24-hour day strip (0..240 SVG units).
type PatternBlock struct {
	X        float64
	W        float64
	LeftPct  float64
	WidthPct float64
	Kind     string // "sleep", "night-sleep"
	Tip      string
}

// PatternMarker is a point event (feed/bottle) on a 24-hour day strip (0..240 SVG units).
type PatternMarker struct {
	X       float64
	LeftPct float64
	Kind    string // "feed", "bottle"
	Tip     string
}

// PatternDayRow is one local day in the 24-hour routine map.
type PatternDayRow struct {
	Label   string
	DateKey string
	Blocks  []PatternBlock
	Markers []PatternMarker
}

// PatternStripView backs the 24-hour routine heatmap/strip card.
type PatternStripView struct {
	HasData bool
	Days    []PatternDayRow
}

// DiaperInsightsView backs wet/dirty diaper output averages.
type DiaperInsightsView struct {
	HasData        bool
	AvgTotalPerDay string
	AvgWetPerDay   string
	AvgDirtyPerDay string
	LastDirtyNote  string
	Chart          BarChart
}

// SolidFoodStat summarizes one food logged in the range.
type SolidFoodStat struct {
	Food     string
	Count    int
	Reaction string
}

// SolidsInsightsView backs the solids explorer card.
type SolidsInsightsView struct {
	HasData     bool
	UniqueFoods int
	TotalMeals  int
	TopFoods    []SolidFoodStat
	Reactions   []SolidFoodStat
}

// SnapshotInsightsView backs the copyable pediatrician checkup summary card.
type SnapshotInsightsView struct {
	RangeLabel string
	Items      []SnapshotItem
	CopyText   string
}

// SnapshotItem is one label/value pair in the pediatrician snapshot.
type SnapshotItem struct {
	Label string
	Value string
}

// PeriodSheetView backs the period create sheet.
type PeriodSheetView struct {
	StartDate  string
	EndDate    string
	Notes      string
	MaxDate    string
	Error      string
	ErrorField string
}

// PeriodEditView backs the period edit sheet.
type PeriodEditView struct {
	ID         int64
	StartDate  string
	EndDate    string
	Notes      string
	MaxDate    string
	Error      string
	ErrorField string
}

// PeriodRow is one logged period displayed in the Trends Cycle card.
type PeriodRow struct {
	ID            int64
	DateLabel     string
	DurationLabel string
	CycleLabel    string
	Active        bool
	Notes         string
	EditURL       string
	BarPct        float64
	BarW          float64
}

// PeriodInsightsView backs the Trends Cycle / Period card.
type PeriodInsightsView struct {
	HasData      bool
	Active       bool
	ActiveID     int64
	TodayISO     string
	StatusLabel  string
	StatusSub    string
	AvgLength    string
	AvgCycle     string
	NextEstimate string
	Calendar     CycleCalendarView
	Rows         []PeriodRow
}

// CycleCalendarDay is one cell in the Mother's View monthly cycle calendar.
type CycleCalendarDay struct {
	DateISO  string
	DayLabel string
	InMonth  bool
	IsToday  bool
	Kind     string // "", "period", "predicted", "fertile", "ovulation"
	Title    string
}

// CycleCalendarView backs the monthly cycle calendar in Mother's View.
type CycleCalendarView struct {
	MonthISO    string
	MonthLabel  string
	PrevMonth   string
	NextMonth   string
	HasForecast bool
	Weeks       [][]CycleCalendarDay
}
