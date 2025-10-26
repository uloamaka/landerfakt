package utility

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"sort"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

type Country struct {
	Name string
	GDP  float64
}

// GenerateSummaryImage creates a summary PNG with total countries, top 5 by GDP, and last refresh timestamp.
func GenerateSummaryImage(countries []Country, filePath string, lastRefresh time.Time) error {
	width := 600
	height := 300

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	bgColor := color.RGBA{R: 230, G: 230, B: 250, A: 255} // lavender
	draw.Draw(img, img.Bounds(), &image.Uniform{bgColor}, image.Point{}, draw.Src)

	addLabel(img, 20, 30, fmt.Sprintf("🌍 Total Countries: %d", len(countries)))
	addLabel(img, 20, 60, fmt.Sprintf("⏰ Last Refresh: %s", lastRefresh.Format("2006-01-02T15:04:05Z")))

	// sort by GDP (descending)
	sort.Slice(countries, func(i, j int) bool {
		return countries[i].GDP > countries[j].GDP
	})

	top := 5
	if len(countries) < 5 {
		top = len(countries)
	}

	addLabel(img, 20, 100, "💰 Top 5 Countries by GDP:")
	y := 130
	for i := 0; i < top; i++ {
		addLabel(img, 40, y, fmt.Sprintf("%d. %s - %.2f", i+1, countries[i].Name, countries[i].GDP))
		y += 25
	}

	out, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer out.Close()

	return png.Encode(out, img)
}

func addLabel(img *image.RGBA, x, y int, label string) {
	col := color.Black
	point := fixed.Point26_6{
		X: fixed.I(x),
		Y: fixed.I(y),
	}
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(col),
		Face: basicfont.Face7x13,
		Dot:  point,
	}
	d.DrawString(label)
}
