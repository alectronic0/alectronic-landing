package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	defaultFFmpegPath = "/usr/bin/ffmpeg"
	maxPreviewWidth   = 800
	maxPreviewHeight  = 450
	webpQuality       = "82"
)

type previewTarget struct {
	URL  string
	Name string
}

var defaultTargets = []previewTarget{
	{URL: "https://date.alec.today/", Name: "date-preview"},
	{URL: "https://hire.alec.today/", Name: "hire-preview"},
	{URL: "https://raminta.coach/", Name: "raminta-preview"},
}

func captureScreenshot(url, pngPath string) error {
	cmd := exec.Command("npx", "-y", "playwright", "screenshot", "--viewport-size=1280,720", url, pngPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("playwright screenshot %s: %w", url, err)
	}
	return nil
}

func convertPNGToWebP(ffmpegPath, pngPath, webpPath string) error {
	if ffmpegPath == "" {
		ffmpegPath = defaultFFmpegPath
	}
	scaleFilter := fmt.Sprintf("scale='min(%d,iw)':'min(%d,ih)':force_original_aspect_ratio=decrease", maxPreviewWidth, maxPreviewHeight)
	cmd := exec.Command(ffmpegPath, "-y", "-i", pngPath, "-vf", scaleFilter, "-c:v", "libwebp", "-quality", webpQuality, webpPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg convert %s -> %s: %w: %s", pngPath, webpPath, err, string(output))
	}
	return nil
}

func captureAndOptimize(outDir, ffmpegPath string, targets []previewTarget) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("create output dir %s: %w", outDir, err)
	}

	for _, target := range targets {
		pngPath := filepath.Join(outDir, target.Name+".png")
		webpPath := filepath.Join(outDir, target.Name+".webp")
		fmt.Printf("Capturing screenshot for %s...\n", target.URL)
		if err := captureScreenshot(target.URL, pngPath); err != nil {
			return err
		}

		fmt.Printf("Optimizing %s -> %s...\n", pngPath, webpPath)
		if err := convertPNGToWebP(ffmpegPath, pngPath, webpPath); err != nil {
			return err
		}
		if err := os.Remove(pngPath); err != nil {
			return fmt.Errorf("remove temp png %s: %w", pngPath, err)
		}
		fmt.Printf("Saved %s\n", webpPath)
	}
	return nil
}

func main() {
	if err := captureAndOptimize("img", defaultFFmpegPath, defaultTargets); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
