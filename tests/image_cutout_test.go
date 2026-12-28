package tests

import (
	"os"
	"testing"

	"github.com/tencent-visvise/visvise-sdk-go/visvise"
)

// TestAtomicAPI_ImageCutout tests the image_cutout API
func TestAtomicAPI_ImageCutout(t *testing.T) {
	if appID == "" || secretKey == "" || rtx == "" {
		t.Skip("Skipping test: VISVISE_APP_ID, VISVISE_SECRET_KEY, or VISVISE_RTX not set")
	}
	inputPath := assetsDir + "/main_view.png"
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		t.Skip("Skipping test: main_view.png not found in tests/assets")
	}

	client := visvise.NewClient(appID, secretKey, visvise.NewClientOptions().SetEnv(visvise.EnvTest))

	result, err := client.ImageCutout(
		[]visvise.FileInput{inputPath},
		visvise.ImageCutoutModeDirect,
		rtx,
		nil,
	)
	if err != nil {
		t.Fatalf("ImageCutout failed: %v", err)
	}
	if len(result.ImageList) != 1 {
		t.Fatalf("Expected 1 result image, got %d", len(result.ImageList))
	}
	t.Logf("PASS: image_cutout - url=%s", result.ImageList[0])
}

// TestAtomicAPI_ImageCutoutWithPolygon tests the image_cutout API with polygon region config
func TestAtomicAPI_ImageCutoutWithPolygon(t *testing.T) {
	if appID == "" || secretKey == "" || rtx == "" {
		t.Skip("Skipping test: VISVISE_APP_ID, VISVISE_SECRET_KEY, or VISVISE_RTX not set")
	}
	inputPath := assetsDir + "/main_view.png"
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		t.Skip("Skipping test: main_view.png not found in tests/assets")
	}

	client := visvise.NewClient(appID, secretKey, visvise.NewClientOptions().SetEnv(visvise.EnvTest))

	opts := visvise.NewImageCutoutOptions().SetPolygons([]visvise.ImageCutoutPolygonGroup{
		{
			Index:        0,
			MaterialType: "opaque",
			Mode:         "low_poly",
			Polygons: []visvise.ImageCutoutPolygon{
				{
					Outer: []visvise.ImageCutoutPoint{
						{X: 10, Y: 10},
						{X: 200, Y: 10},
						{X: 200, Y: 300},
						{X: 10, Y: 300},
					},
				},
			},
		},
	})

	result, err := client.ImageCutout(
		[]visvise.FileInput{inputPath},
		visvise.ImageCutoutModeBox,
		rtx,
		opts,
	)
	if err != nil {
		t.Fatalf("ImageCutout with polygon failed: %v", err)
	}
	if len(result.ImageList) != 1 {
		t.Fatalf("Expected 1 result image, got %d", len(result.ImageList))
	}
	t.Logf("PASS: image_cutout(polygon) - url=%s", result.ImageList[0])
}
