package core

import (
	"image"
	"image/color"
	"runtime"
	"strings"
	"testing"

	"github.com/somebodyawesome-dev/awesome-ascii.git/utils"
)

func paint(size int, lit func(x, y int) bool) image.Gray {
	img := image.NewGray(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if lit(x, y) {
				img.SetGray(x, y, color.Gray{Y: 255})
			}
		}
	}
	return *img
}

func TestScaleImageCompensatesForCellShape(t *testing.T) {
	if got := ScaleImage(image.NewRGBA(image.Rect(0, 0, 100, 100)), 40).Bounds().Size(); got != image.Pt(40, 20) {
		t.Errorf("square image scaled to %v, want 40x20", got)
	}
	if got := ScaleImage(image.NewRGBA(image.Rect(0, 0, 1000, 1)), 40).Bounds().Dy(); got != 1 {
		t.Errorf("very wide image has %d rows, want 1", got)
	}
}

func TestSobelEdgeCharacters(t *testing.T) {
	tests := map[string]struct {
		lit  func(x, y int) bool
		want string
	}{
		"vertical, dark to light":   {func(x, y int) bool { return x >= 5 }, "|"},
		"vertical, light to dark":   {func(x, y int) bool { return x < 5 }, "|"},
		"horizontal, dark to light": {func(x, y int) bool { return y >= 5 }, "_"},
		"horizontal, light to dark": {func(x, y int) bool { return y < 5 }, "_"},
		"rising, dark to light":     {func(x, y int) bool { return x+y >= 10 }, "/"},
		"rising, light to dark":     {func(x, y int) bool { return x+y < 10 }, "/"},
		"falling, dark to light":    {func(x, y int) bool { return x >= y }, "\\"},
		"falling, light to dark":    {func(x, y int) bool { return x < y }, "\\"},
		"flat image has no edges":   {func(x, y int) bool { return true }, ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			art := ApplySobel(paint(10, tt.lit)).ApplyEgdesToAscii(false, nil)
			drawn := strings.Join(strings.Fields(art), "")
			if strings.Trim(drawn, tt.want) != "" || (drawn == "") != (tt.want == "") {
				t.Errorf("want only %q, got:\n%s", tt.want, art)
			}
		})
	}
}

func TestSobelColored(t *testing.T) {
	gray := paint(10, func(x, y int) bool { return x >= 5 })
	red := image.NewRGBA(gray.Bounds())
	for i := 0; i < len(red.Pix); i += 4 {
		red.Pix[i], red.Pix[i+3] = 255, 255
	}
	edges := ApplySobel(gray)

	colored := edges.ApplyEgdesToAscii(true, red)
	if !strings.Contains(colored, "\033[38;2;255;0;0m|\033[0m") {
		t.Errorf("edges are not colored: %q", colored)
	}
	plain := strings.NewReplacer("\033[38;2;255;0;0m", "", "\033[0m", "").Replace(colored)
	if plain != edges.ApplyEgdesToAscii(false, nil) {
		t.Error("color changed the drawing")
	}
}

func TestOutputDoesNotDependOnConcurrency(t *testing.T) {
	img, err := utils.OpenImage("../images/cat.jpg")
	if err != nil {
		t.Fatal(err)
	}
	render := func() string {
		scaled := ScaleImage(img, 150)
		gray := ConvertToGrayscale(scaled)
		return ConvertImageToASCII(false, img, 150, Extended) + ApplySobel(gray).ApplyEgdesToAscii(true, scaled)
	}

	procs := runtime.GOMAXPROCS(1)
	want := render()
	runtime.GOMAXPROCS(max(procs, 8))
	defer runtime.GOMAXPROCS(procs)
	for i := 0; i < 20; i++ {
		if render() != want {
			t.Fatal("output differs between runs")
		}
	}
}
