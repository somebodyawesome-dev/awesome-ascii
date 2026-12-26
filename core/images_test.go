package core

import (
	"runtime"
	"testing"

	"github.com/somebodyawesome-dev/awesome-ascii.git/utils"
)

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
