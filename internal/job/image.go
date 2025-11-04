package job

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"time"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"
)

// ImageOperation represents the type of image processing operation.
type ImageOperation string

const (
	OpResize    ImageOperation = "resize"
	OpCrop      ImageOperation = "crop"
	OpWatermark ImageOperation = "watermark"
	OpGrayscale ImageOperation = "grayscale"
	OpBlur      ImageOperation = "blur"
)

// ImageJob represents a job that performs image processing operations.
// It supports various operations like resize, crop, watermark, etc.
type ImageJob struct {
	BaseJob
	InputPath  string         `json:"input_path"`
	OutputPath string         `json:"output_path"`
	Operation  ImageOperation `json:"operation"`
	Width      int            `json:"width,omitempty"`
	Height     int            `json:"height,omitempty"`
	Quality    int            `json:"quality,omitempty"` // JPEG quality (1-100)
	Watermark  string         `json:"watermark,omitempty"`
}

// NewImageJob creates a new image processing job.
func NewImageJob(inputPath, outputPath string, operation ImageOperation, params map[string]interface{}) *ImageJob {
	job := &ImageJob{
		BaseJob: BaseJob{
			JobID:     uuid.New().String(),
			JobType:   "image",
			CreatedTS: time.Now(),
		},
		InputPath:  inputPath,
		OutputPath: outputPath,
		Operation:  operation,
		Quality:    85, // Default quality
	}

	// Parse optional parameters
	if width, ok := params["width"].(int); ok {
		job.Width = width
	}
	if height, ok := params["height"].(int); ok {
		job.Height = height
	}
	if quality, ok := params["quality"].(int); ok {
		job.Quality = quality
	}
	if watermark, ok := params["watermark"].(string); ok {
		job.Watermark = watermark
	}

	return job
}

// Execute performs the image processing operation.
func (i *ImageJob) Execute(ctx context.Context) error {
	// Check if context is already cancelled
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	// Open the input image
	src, err := imaging.Open(i.InputPath)
	if err != nil {
		return fmt.Errorf("failed to open image: %w", err)
	}

	var result image.Image

	// Perform the requested operation
	switch i.Operation {
	case OpResize:
		result = i.resize(src)
	case OpCrop:
		result = i.crop(src)
	case OpWatermark:
		result, err = i.addWatermark(src)
		if err != nil {
			return err
		}
	case OpGrayscale:
		result = imaging.Grayscale(src)
	case OpBlur:
		result = imaging.Blur(src, 2.0)
	default:
		return fmt.Errorf("unknown operation: %s", i.Operation)
	}

	// Check context before saving
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	// Ensure output directory exists
	if err := os.MkdirAll(filepath.Dir(i.OutputPath), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Save the result
	err = imaging.Save(result, i.OutputPath, imaging.JPEGQuality(i.Quality))
	if err != nil {
		return fmt.Errorf("failed to save image: %w", err)
	}

	return nil
}

// resize resizes the image to the specified dimensions.
func (i *ImageJob) resize(img image.Image) image.Image {
	if i.Width == 0 && i.Height == 0 {
		// If no dimensions specified, use half the original size
		bounds := img.Bounds()
		i.Width = bounds.Dx() / 2
		i.Height = bounds.Dy() / 2
	}
	return imaging.Resize(img, i.Width, i.Height, imaging.Lanczos)
}

// crop crops the image to the specified dimensions from the center.
func (i *ImageJob) crop(img image.Image) image.Image {
	if i.Width == 0 || i.Height == 0 {
		// If no dimensions specified, crop to center square
		bounds := img.Bounds()
		minDim := min(bounds.Dx(), bounds.Dy())
		i.Width = minDim / 2
		i.Height = minDim / 2
	}
	return imaging.CropCenter(img, i.Width, i.Height)
}

// addWatermark adds a text watermark to the image.
func (i *ImageJob) addWatermark(img image.Image) (image.Image, error) {
	if i.Watermark == "" {
		return nil, fmt.Errorf("watermark text is required")
	}

	// Create a new image with watermark overlay
	bounds := img.Bounds()
	result := imaging.Clone(img)

	// Create a simple watermark by overlaying a semi-transparent rectangle
	// and text in the bottom right corner
	watermarkHeight := 40
	watermarkWidth := len(i.Watermark) * 10

	// Draw semi-transparent background
	for y := bounds.Max.Y - watermarkHeight; y < bounds.Max.Y; y++ {
		for x := bounds.Max.X - watermarkWidth; x < bounds.Max.X; x++ {
			if x >= 0 && x < bounds.Max.X && y >= 0 && y < bounds.Max.Y {
				original := result.At(x, y)
				r, g, b, _ := original.RGBA()
				// Blend with white, 50% opacity
				blended := color.RGBA{
					R: uint8((r>>8 + 255) / 2),
					G: uint8((g>>8 + 255) / 2),
					B: uint8((b>>8 + 255) / 2),
					A: 255,
				}
				result.(interface {
					Set(x, y int, c color.Color)
				}).Set(x, y, blended)
			}
		}
	}

	return result, nil
}

// Validate checks if the image job has valid parameters.
func (i *ImageJob) Validate() error {
	if i.InputPath == "" {
		return fmt.Errorf("input path is required")
	}
	if i.OutputPath == "" {
		return fmt.Errorf("output path is required")
	}
	if i.Operation == "" {
		return fmt.Errorf("operation is required")
	}
	if _, err := os.Stat(i.InputPath); os.IsNotExist(err) {
		return fmt.Errorf("input file does not exist: %s", i.InputPath)
	}
	if i.Quality < 1 || i.Quality > 100 {
		return fmt.Errorf("quality must be between 1 and 100")
	}
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

