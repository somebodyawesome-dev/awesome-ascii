package core

import (
	"image"
	"runtime"
	"testing"

	"github.com/somebodyawesome-dev/awesome-ascii.git/utils"
)

func TestScaleImageCompensatesForCellShape(t *testing.T) {
	if got := ScaleImage(image.NewRGBA(image.Rect(0, 0, 100, 100)), 40).Bounds().Size(); got != image.Pt(40, 20) {
		t.Errorf("square image scaled to %v, want 40x20", got)
	}
	if got := ScaleImage(image.NewRGBA(image.Rect(0, 0, 1000, 1)), 40).Bounds().Dy(); got != 1 {
		t.Errorf("very wide image has %d rows, want 1", got)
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
		return ConvertImageToASCII(false, img, 150, Extended) + ApplySobel(gray).ApplyEgdesToAscii()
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
