package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/henrwal/postatron-cli/apiv1"
	"github.com/spf13/cobra"
)

// newRenderSlidesCommand draws the slides of a slideshow (a TikTok photo
// post or a carousel) from text, and prints the upload ids to pass to
// create-post --media-ids.
func newRenderSlidesCommand(g *globals) *cobra.Command {
	var (
		texts []string
		from  string
		req   apiv1.RenderSlidesRequest
		brand apiv1.SlideBrand
	)
	cmd := &cobra.Command{
		Use:   "render-slides",
		Short: "Draw slides from text for a TikTok photo post or a carousel",
		Long: "Draw slides from text: each --slide is one slide's words, set in large type on a plain colour. " +
			"For photos behind the words, give --from a JSON file (or - for standard input) with the request: " +
			`{"slides": [{"text": "...", "image_url": "https://..."}, {"text": "...", "image_id": "<upload id>"}], "style": "box"}. ` +
			"Prints an upload id for each slide, to pass to create-post --media-ids in order.",
		Example: `  postatron render-slides --slide "5 habits that changed my mornings" --slide "1. Phone stays in the kitchen"
  postatron render-slides --photos "cosy morning coffee" --slide "5 habits that changed my mornings" --slide "1. Phone stays in the kitchen"
  postatron render-slides --brand-text etuda.app --brand-logo-url https://example.com/logo.png --slide "Track your practice"
  postatron render-slides --from slides.json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			body := req
			if from != "" {
				var raw []byte
				var err error
				if from == "-" {
					raw, err = io.ReadAll(cmd.InOrStdin())
				} else {
					raw, err = os.ReadFile(from)
				}
				if err != nil {
					return fmt.Errorf("reading %s: %w", from, err)
				}
				if err := json.Unmarshal(raw, &body); err != nil {
					return fmt.Errorf("%s is not a render-slides request: %w", from, err)
				}
				// Flags given beside the file win over it.
				for name, value := range map[string]*string{"size": &body.Size, "style": &body.Style, "position": &body.Position, "background": &body.Background, "photos": &body.Photos} {
					if cmd.Flags().Changed(name) {
						*value, _ = cmd.Flags().GetString(name)
					}
				}
			}
			// Brand flags fill in, or win over, the file's brand.
			flags := cmd.Flags()
			if flags.Changed("brand-text") || flags.Changed("brand-logo-url") || flags.Changed("brand-logo-id") {
				if body.Brand == nil {
					body.Brand = &apiv1.SlideBrand{}
				}
				if flags.Changed("brand-text") {
					body.Brand.Text = brand.Text
				}
				if flags.Changed("brand-logo-url") {
					body.Brand.LogoURL = brand.LogoURL
				}
				if flags.Changed("brand-logo-id") {
					body.Brand.LogoID = brand.LogoID
				}
			}
			for _, text := range texts {
				body.Slides = append(body.Slides, apiv1.SlideInput{Text: text})
			}
			if len(body.Slides) == 0 {
				return fmt.Errorf("give at least one --slide, or --from a file")
			}
			out, err := g.ops().RenderSlides(cmd.Context(), body)
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, out)
			}
			fmt.Fprintf(g.out, "%d slides, %d by %d\n", len(out.Slides), out.Width, out.Height)
			for i, slide := range out.Slides {
				fmt.Fprintf(g.out, "%2d  %s  %s\n", i+1, slide.ID, slide.URL)
				if slide.Photo != nil {
					fmt.Fprintf(g.out, "    photo by %s on Pixabay, %s\n", slide.Photo.Photographer, slide.Photo.URL)
				}
			}
			for _, warning := range out.Warnings {
				fmt.Fprintf(g.out, "Note: %s\n", warning)
			}
			fmt.Fprintf(g.out, "Media ids: %s\n", strings.Join(out.MediaIDs, ","))
			return nil
		},
	}
	cmd.Flags().StringArrayVar(&texts, "slide", nil, "one slide's words; repeat for each slide, in order")
	cmd.Flags().StringVar(&from, "from", "", "a JSON file with the whole request, for photos behind the words (- reads standard input)")
	cmd.Flags().StringVar(&req.Size, "size", "", "portrait (1080x1920, the default), feed (1080x1350) or square")
	cmd.Flags().StringVar(&req.Style, "style", "", "outline (the default), box or plain")
	cmd.Flags().StringVar(&req.Position, "position", "", "auto (the default: centred, or on a photo wherever it is calmest), center, top or bottom")
	cmd.Flags().StringVar(&req.Background, "background", "", "colour of slides with no photo, as #rrggbb")
	cmd.Flags().StringVar(&req.Photos, "photos", "", "a search for free stock photos (Pixabay) behind every slide, such as \"cosy morning coffee\"")
	cmd.Flags().StringVar(&brand.Text, "brand-text", "", "a short line, such as your web address, small at the foot of every slide")
	cmd.Flags().StringVar(&brand.LogoURL, "brand-logo-url", "", "a public https link to a logo, small at the foot of every slide")
	cmd.Flags().StringVar(&brand.LogoID, "brand-logo-id", "", "an upload id for a logo, instead of --brand-logo-url")
	return cmd
}
