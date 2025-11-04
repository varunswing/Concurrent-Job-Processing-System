# Test Data Directory

This directory contains test files used by the job processing system.

## Image Processing Tests

To test image processing functionality, place a test image file here:

- `test_image.jpg` - A sample JPEG image for testing image operations

You can use any JPEG image file. The system will use it to demonstrate:
- Resizing
- Cropping
- Grayscale conversion
- Blur effects
- Watermarking

## Usage

When running the example application (`make run-example`), if a test image is present, it will:
1. Create processed versions in `output/images/`
2. Demonstrate all image operations
3. Show processing times and results

If no test image is present, the image processing examples will be skipped with a helpful message.

