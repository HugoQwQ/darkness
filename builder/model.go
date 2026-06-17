package builder

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/HugoQwQ/darkness/config"
	"github.com/HugoQwQ/darkness/utils"
	"github.com/phuslu/log"
)

const vanillaModelPath = "./resource/1.8.9/assets/minecraft/"

// BuildModels builds all models in the given path
func BuildModels(path string) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		name := entry.Name()
		folderPath := filepath.Join(path, name)

		switch name {
		case "block":
			if ok, err := BuildBlock(folderPath); err != nil {
				return err
			} else if ok {
				continue
			}
		case "item":
			if ok, err := BuildItem(folderPath); err != nil {
				return err
			} else if ok {
				continue
			}
		}

		if err := utils.BuildAnyway(folderPath); err != nil {
			return err
		}
	}

	return nil
}

// BuildBlock builds the block model folder
func BuildBlock(jsonPath string) (bool, error) {
	vanillaPath := filepath.Join(vanillaModelPath, "gray", "models", "block/")
	bm, err := NewBuildModel(vanillaPath, jsonPath)
	if err != nil {
		return false, err
	}

	if err := bm.BuildModelBase(); err != nil {
		return false, err
	}

	return true, nil
}

// BuildItem builds the item model folder
func BuildItem(jsonPath string) (bool, error) {
	vanillaPath := filepath.Join(vanillaModelPath, "gray", "models", "item/")
	bm, err := NewBuildModel(vanillaPath, jsonPath)
	if err != nil {
		return false, err
	}

	blockState := config.Cfg.Texture.Blocks
	itemState := config.Cfg.Texture.Items

	if config.Cfg.Isolate && blockState != itemState {
		outputPath, err := utils.TurnOutputPath(jsonPath)
		if err != nil {
			return false, err
		}

		// pngDst is the path for textures/blocks/gray/
		pngDst := outputPath[:len(outputPath)-len("models/item")] + "textures/blocks/gray/"

		if blockState {
			// change block but not item
			if err := buildItemJson(jsonPath); err != nil {
				log.Warn().Err(err).Msg("Failed to build item json")
			}

			// modify texture
			pngVanSrc := filepath.Join(vanillaModelPath, "textures", "blocks/")
			pngPackSrc := jsonPath[:len(jsonPath)-len("models/item")] + "textures/blocks/"

			entries, err := os.ReadDir(pngVanSrc)
			if err != nil {
				return false, err
			}

			for _, entry := range entries {
				if !strings.HasSuffix(strings.ToLower(entry.Name()), ".png") {
					continue
				}

				var pngSrc string
				customPath := filepath.Join(pngPackSrc, entry.Name())
				if _, err := os.Stat(customPath); err == nil {
					pngSrc = customPath
				} else {
					pngSrc = filepath.Join(pngVanSrc, entry.Name())
				}

				if err := utils.CopyFile(pngSrc, pngDst); err != nil {
					log.Warn().Str("file", entry.Name()).Err(err).Msg("Failed to copy texture")
				}

				// dynamic check
				mcmetaPath := pngSrc + ".mcmeta"
				if _, err := os.Stat(mcmetaPath); err == nil {
					if err := utils.CopyFile(mcmetaPath, pngDst); err != nil {
						log.Warn().Str("file", entry.Name()).Err(err).Msg("Failed to copy mcmeta")
					}
				}
			}
		} else {
			// change item but not block
			if err := buildItemJson(jsonPath); err != nil {
				log.Warn().Err(err).Msg("Failed to build item json")
			}

			// modify texture
			pngVanSrc := filepath.Join(vanillaModelPath, "textures", "blocks/")
			pngGraySrc := filepath.Join(vanillaModelPath, "gray", "textures", "blocks/")
			pngPackSrc := jsonPath[:len(jsonPath)-len("models/item")] + "textures/blocks/"

			entries, err := os.ReadDir(pngVanSrc)
			if err != nil {
				return false, err
			}

			for _, entry := range entries {
				if !strings.HasSuffix(strings.ToLower(entry.Name()), ".png") {
					continue
				}

				var pngSrc string
				customPath := filepath.Join(pngPackSrc, entry.Name())
				if _, err := os.Stat(customPath); err == nil {
					pngSrc = customPath
					// grayscale custom texture
					img, err := utils.Build(pngSrc)
					if err != nil {
						log.Warn().Str("file", entry.Name()).Err(err).Msg("Failed to build texture")
						continue
					}
					if err := os.MkdirAll(pngDst, 0755); err != nil {
						return false, err
					}
					dst := filepath.Join(pngDst, entry.Name())
					if err := utils.SaveTo(img, dst); err != nil {
						log.Warn().Str("file", entry.Name()).Err(err).Msg("Failed to save texture")
					}
				} else {
					pngSrc = filepath.Join(pngGraySrc, entry.Name())
					if err := utils.CopyFile(pngSrc, pngDst); err != nil {
						log.Warn().Str("file", entry.Name()).Err(err).Msg("Failed to copy gray texture")
					}
				}

				// dynamic check
				mcmetaPath := pngSrc + ".mcmeta"
				if _, err := os.Stat(mcmetaPath); err == nil {
					if err := utils.CopyFile(mcmetaPath, pngDst); err != nil {
						log.Warn().Str("file", entry.Name()).Err(err).Msg("Failed to copy mcmeta")
					}
				}
			}
		}
	}

	if err := bm.BuildModelBase(); err != nil {
		return false, err
	}

	return true, nil
}

// buildItemJson copies the item and block json files for isolate mode
func buildItemJson(jsonPath string) error {
	outputPath, err := utils.TurnOutputPath(jsonPath)
	if err != nil {
		return err
	}

	// make item-json locate to modified block-json path
	itemJsonSrc := filepath.Join(vanillaModelPath, "gray", "models", "item/")
	itemJsonDst := outputPath

	entries, err := os.ReadDir(itemJsonSrc)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			src := filepath.Join(itemJsonSrc, entry.Name())
			if err := utils.CopyFile(src, itemJsonDst); err != nil {
				log.Warn().Str("file", entry.Name()).Err(err).Msg("Failed to copy item json")
			}
		}
	}

	// make block-json locate to modified block-texture path
	blockJsonSrc := filepath.Join(vanillaModelPath, "gray", "models", "block/")
	blockJsonDst := outputPath[:len(outputPath)-len("item")] + "block/gray"

	entries, err = os.ReadDir(blockJsonSrc)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			src := filepath.Join(blockJsonSrc, entry.Name())
			if err := utils.CopyFile(src, blockJsonDst); err != nil {
				log.Warn().Str("file", entry.Name()).Err(err).Msg("Failed to copy block json")
			}
		}
	}

	return nil
}