package apiv1

// Slide sizes, styles and positions for RenderSlidesRequest.
const (
	// SlideSizePortrait is 9:16, 1080 by 1920: TikTok, Reels and Stories.
	SlideSizePortrait = "portrait"
	// SlideSizeFeed is 4:5, 1080 by 1350: the Instagram feed.
	SlideSizeFeed = "feed"
	// SlideSizeSquare is 1:1, 1080 by 1080.
	SlideSizeSquare = "square"

	// SlideStyleOutline is white type with a black outline, TikTok's
	// classic look.
	SlideStyleOutline = "outline"
	// SlideStyleBox is black type on white boxes, one per line.
	SlideStyleBox = "box"
	// SlideStylePlain is type with a soft shadow, the photo dimmed a little.
	SlideStylePlain = "plain"

	// SlidePositionAuto, the default, centres the words on a plain colour
	// and on a photo puts them wherever the photo is calmest.
	SlidePositionAuto   = "auto"
	SlidePositionCenter = "center"
	SlidePositionTop    = "top"
	SlidePositionBottom = "bottom"

	// MaxSlides is the most slides one request draws, as many photos as
	// TikTok takes in one post.
	MaxSlides = 35
	// MaxSlideTextRunes is the most text one slide takes, in characters.
	MaxSlideTextRunes = 300
	// MaxPhotoSearchRunes is the longest photo search, in characters.
	MaxPhotoSearchRunes = 100
	// MaxPhotoSearches is the most different photo searches one request
	// makes: Photos and every slide's Photo together.
	MaxPhotoSearches = 10
	// MaxSlideBrandRunes is the longest brand line, in characters: room
	// for a web address or a handle.
	MaxSlideBrandRunes = 40

	// SlidePhotoSourcePixabay marks a photo found on Pixabay.
	SlidePhotoSourcePixabay = "pixabay"
)

// RenderSlidesRequest is the body of POST /v1/slides: the slides of a
// slideshow, drawn as images and stored as uploads, ready for media_ids.
type RenderSlidesRequest struct {
	// Slides are drawn in order, 1 to MaxSlides of them.
	Slides []SlideInput `json:"slides"`
	// Size is portrait (the default), feed or square.
	Size string `json:"size,omitempty"`
	// Style is outline (the default), box or plain.
	Style string `json:"style,omitempty"`
	// Position is where the words sit: auto (the default: centred, or on a
	// photo wherever it is calmest), center, top or bottom.
	Position string `json:"position,omitempty"`
	// Background is the colour of slides with no photo, as #rrggbb; by
	// default near-black.
	Background string `json:"background,omitempty"`
	// Photos is a search for free stock photos, such as "cosy morning
	// coffee", for every slide with no photo of its own and no Background
	// of its own. Postatron finds a set on Pixabay, from one photographer
	// where it can so the slides look like one shoot, and never repeats a
	// photo while it has others.
	Photos string `json:"photos,omitempty"`
	// Brand is a maker's mark drawn small at the foot of every slide, below
	// the words: a logo, a short line such as a web address, or both.
	Brand *SlideBrand `json:"brand,omitempty"`
}

// SlideBrand is a logo and a line drawn side by side, centred at the foot
// of every slide. Give a logo, a line, or both.
type SlideBrand struct {
	// Text is a short line, such as a web address or a handle, up to
	// MaxSlideBrandRunes characters.
	Text string `json:"text,omitempty"`
	// LogoURL is a public https link to the logo. A PNG with a transparent
	// background is drawn as it is; an opaque one, such as an app icon,
	// gets rounded corners.
	LogoURL string `json:"logo_url,omitempty"`
	// LogoID is an upload id (create_upload, or a file attached in the
	// chat) for the logo, instead of LogoURL.
	LogoID string `json:"logo_id,omitempty"`
}

// SlideInput is one slide: words, a photo behind them, or both.
type SlideInput struct {
	// Text is set as large as it fits, up to MaxSlideTextRunes characters;
	// a line break starts a new line. Emoji cannot be drawn and are left out.
	Text string `json:"text,omitempty"`
	// ImageURL is a public https link to a photo for the background,
	// cropped from its centre to fill the slide.
	ImageURL string `json:"image_url,omitempty"`
	// ImageID is an upload id (create_upload, or a file attached in the
	// chat) for the background photo, instead of ImageURL.
	ImageID string `json:"image_id,omitempty"`
	// Background is this slide's colour when it has no photo, as #rrggbb.
	// A slide with its own Background stays a plain colour even when the
	// request asks for Photos.
	Background string `json:"background,omitempty"`
	// Photo is a search for this slide's stock photo alone, instead of
	// ImageURL, ImageID or the request's Photos.
	Photo string `json:"photo,omitempty"`
}

// RenderedSlides is what POST /v1/slides returns.
type RenderedSlides struct {
	// MediaIDs are the slides' upload ids, in order, for create_post's
	// media_ids.
	MediaIDs []string `json:"media_ids"`
	// Slides are the same uploads with a link to each image, to show the
	// person before anything is posted.
	Slides []RenderedSlide `json:"slides"`
	// Width and Height are every slide's size in pixels.
	Width  int `json:"width"`
	Height int `json:"height"`
	// Warnings say what was left out, such as emoji.
	Warnings []string `json:"warnings,omitempty"`
	// Hint says what to do next, in a sentence or two.
	Hint string `json:"hint"`
}

// RenderedSlide is one drawn slide.
type RenderedSlide struct {
	// ID is the slide's upload id.
	ID string `json:"id"`
	// URL is the slide's image, a JPEG.
	URL string `json:"url"`
	// Photo credits the stock photo behind the slide, when it has one.
	Photo *SlidePhoto `json:"photo,omitempty"`
}

// SlidePhoto is where a slide's stock photo came from.
type SlidePhoto struct {
	// Source is where it was found: pixabay.
	Source string `json:"source"`
	// Photographer is the name the photographer goes by there.
	Photographer string `json:"photographer"`
	// URL is the photo's own page.
	URL string `json:"url"`
}
