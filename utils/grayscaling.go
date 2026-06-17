package utils

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/HugoQwQ/darkness/config"
	"github.com/disintegration/imaging"
	"github.com/phuslu/log"
)

func Build(src string) (image.Image, error) {
	f, err := os.Open(src)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}

	bounds := img.Bounds()
	dst := image.NewNRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r16, g16, b16, a16 := img.At(x, y).RGBA()

			r := int(r16 >> 8)
			g := int(g16 >> 8)
			b := int(b16 >> 8)

			gray := (299*r + 587*g + 114*b + 500) / 1000

			gray = int(math.Round(float64(gray) * config.Cfg.Brightness))

			if gray > 255 {
				gray = 255
			}

			v := uint8(gray)

			dst.SetNRGBA(x, y, color.NRGBA{
				R: v,
				G: v,
				B: v,
				A: uint8(a16 >> 8),
			})
		}
	}

	return dst, nil
}

func BuildOld(src string) (image.Image, error) {
	img, err := imaging.Open(src, imaging.AutoOrientation(true))
	if err != nil {
		return nil, err
	}
	rgba := imaging.Clone(img)
	bounds := rgba.Bounds()
	width, height := bounds.Dx(), bounds.Dy()

	result := image.NewRGBA(bounds)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			orig := rgba.At(x, y)
			r, g, b, a := orig.RGBA()
			r8, g8, b8 := uint8(r>>8), uint8(g>>8), uint8(b>>8)
			a8 := uint8(a >> 8)

			gray := uint8(0.2126*float64(r8) + 0.7152*float64(g8) + 0.0722*float64(b8))

			adjusted := float64(gray) * config.Cfg.Brightness
			if adjusted > 255 {
				adjusted = 255
			} else if adjusted < 0 {
				adjusted = 0
			}
			grayAdj := uint8(adjusted)

			result.SetRGBA(x, y, color.RGBA{grayAdj, grayAdj, grayAdj, a8})
		}
	}
	return result, nil
}

func SaveFrom(img image.Image, src string) error {
	dst, err := TurnOutputPath(src)
	if err != nil {
		return err
	}
	return SaveTo(img, dst)
}

func SaveTo(img image.Image, dst string) error {
	parent := GetParentPath(dst)
	log.Debug().Str("dst", dst).Str("parent", parent).Msg("SaveTo")
	if err := os.MkdirAll(parent, 0755); err != nil {
		return err
	}
	f, err := os.Create(dst)
	if err != nil {
		log.Error().Err(err).Str("dst", dst).Msg("Create failed")
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
func BuildDir(src string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		fullPath := filepath.Join(src, entry.Name())
		if entry.IsDir() {
			if err := BuildDir(fullPath); err != nil {
				return err
			}
			continue
		}
		if entry.Type().IsRegular() && strings.HasSuffix(strings.ToLower(entry.Name()), ".png") {
			img, err := Build(fullPath)
			if err != nil {
				return err
			}
			if err := SaveFrom(img, fullPath); err != nil {
				return err
			}
		} else {
			if err := BuildAnyway(fullPath); err != nil {
				return err
			}
		}
	}
	return nil
}

func BuildFile(src string) error {
	orig, err := imaging.Open(src)
	if err != nil {
		return err
	}
	processed, err := Build(src)
	if err != nil {
		return err
	}
	if !CompareImages(orig, processed) {
		return SaveFrom(processed, src)
	}
	return nil
}

func BuildVanillaDir(vanillaPath, resourcePath, item string) error {
	vanillaSrc := filepath.Join(vanillaPath, item)
	customSrc := filepath.Join(resourcePath, item)

	entries, err := os.ReadDir(vanillaSrc)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == "list.dat" || strings.HasPrefix(name, ".") {
			continue
		}
		if entry.IsDir() {
			if err := BuildVanillaDir(vanillaSrc, customSrc, name); err != nil {
				return err
			}
		} else {
			if strings.HasSuffix(strings.ToLower(name), ".png") {
				if err := BuildVanillaFile(vanillaSrc, customSrc, name); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func BuildVanillaFile(vanillaPath, resourcePath, item string) error {
	src := filepath.Join(vanillaPath, item)
	dstDir, err := TurnOutputPath(resourcePath)
	if err != nil {
		return err
	}
	dst := filepath.Join(dstDir, item)

	vanillaImg, err := imaging.Open(src)
	if err != nil {
		return err
	}
	processed, err := Build(src)
	if err != nil {
		return err
	}
	if !CompareImages(vanillaImg, processed) {
		if err := SaveTo(processed, dst); err != nil {
			return err
		}
		mcmetaSrc := src + ".mcmeta"
		if _, err := os.Stat(mcmetaSrc); err == nil {
			if err := CopyFile(mcmetaSrc, dstDir); err != nil {
				return err
			}
		}
	}
	return nil
}

func CompareImages(img1, img2 image.Image) bool {
	rgba1 := imaging.Clone(img1)
	rgba2 := imaging.Clone(img2)

	bounds1 := rgba1.Bounds()
	bounds2 := rgba2.Bounds()
	if bounds1 != bounds2 {
		return false
	}
	width, height := bounds1.Dx(), bounds1.Dy()
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c1 := rgba1.At(x, y)
			c2 := rgba2.At(x, y)
			r1, g1, b1, a1 := c1.RGBA()
			r2, g2, b2, a2 := c2.RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 || a1 != a2 {
				return false
			}
		}
	}
	return true
}
