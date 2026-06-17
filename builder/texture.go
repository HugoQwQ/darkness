package builder

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/HugoQwQ/darkness/config"
	"github.com/HugoQwQ/darkness/utils"
	"github.com/disintegration/imaging"
	"github.com/phuslu/log"
)

const vanillaResourcePath = "./resource/1.8.9/assets/minecraft/textures/"

// BuildTextures builds all textures in the given path
func BuildTextures(path string) error {
	vanillaPath := vanillaResourcePath
	textures := []string{"blocks", "colormap", "effect", "entity", "environment", "font", "gui",
		"items", "map", "misc", "models", "painting", "particle"}
	check := make([]string, len(textures))
	copy(check, textures)

	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		name := entry.Name()
		folderPath := filepath.Join(path, name)

		switch name {
		case "blocks":
			if ok, err := BuildBlocks(folderPath); err != nil {
				return err
			} else if ok {
				check = removeFromSlice(check, name)
				continue
			}
		case "colormap":
			if ok, err := BuildColormap(folderPath); err != nil {
				return err
			} else if ok {
				check = removeFromSlice(check, name)
				continue
			}
		case "effect":
			if ok, err := BuildEffect(folderPath); err != nil {
				return err
			} else if ok {
				check = removeFromSlice(check, name)
				continue
			}
		case "entity":
			if ok, err := BuildEntity(folderPath); err != nil {
				return err
			} else if ok {
				check = removeFromSlice(check, name)
				continue
			}
		case "environment":
			if ok, err := BuildEnvironment(folderPath); err != nil {
				return err
			} else if ok {
				check = removeFromSlice(check, name)
				continue
			}
		case "font":
			if ok, err := BuildFont(folderPath); err != nil {
				return err
			} else if ok {
				check = removeFromSlice(check, name)
				continue
			}
		case "gui":
			if ok, err := BuildGUI(folderPath); err != nil {
				return err
			} else if ok {
				check = removeFromSlice(check, name)
				continue
			}
		case "items":
			if ok, err := BuildItems(folderPath); err != nil {
				return err
			} else if ok {
				check = removeFromSlice(check, name)
				continue
			}
		case "map":
			if ok, err := BuildMap(folderPath); err != nil {
				return err
			} else if ok {
				check = removeFromSlice(check, name)
				continue
			}
		case "misc":
			if ok, err := BuildMisc(folderPath); err != nil {
				return err
			} else if ok {
				check = removeFromSlice(check, name)
				continue
			}
		case "models":
			armorPath := filepath.Join(folderPath, "armor")
			if ok, err := BuildArmor(armorPath); err != nil {
				return err
			} else if ok {
				check = removeFromSlice(check, name)
				continue
			}
		case "painting":
			if ok, err := BuildPainting(folderPath); err != nil {
				return err
			} else if ok {
				check = removeFromSlice(check, name)
				continue
			}
		case "particle":
			if ok, err := BuildParticle(folderPath); err != nil {
				return err
			} else if ok {
				check = removeFromSlice(check, name)
				continue
			}
		}

		if err := utils.BuildAnyway(folderPath); err != nil {
			return err
		}
	}

	// folders this pack didn't modify but need to grayscale
	for _, texture := range textures {
		if !shouldBuildTexture(texture) {
			continue
		}
		if !contains(check, texture) {
			continue
		}
		if err := utils.BuildVanillaDir(vanillaPath, path, texture); err != nil {
			log.Warn().Str("texture", texture).Err(err).Msg("Failed to build vanilla texture dir")
		}
	}

	return nil
}

// shouldBuildTexture checks if a texture category should be built
func shouldBuildTexture(name string) bool {
	cfg := config.Cfg.Texture
	switch name {
	case "blocks":
		return cfg.Blocks
	case "colormap":
		return cfg.Colormap
	case "effect":
		return cfg.Effect
	case "entity":
		return cfg.Entity
	case "environment":
		return cfg.Environment
	case "font":
		return cfg.Font
	case "gui":
		return cfg.Gui
	case "items":
		return cfg.Items
	case "map":
		return cfg.Map
	case "misc":
		return cfg.Misc
	case "models":
		return cfg.Models
	case "painting":
		return cfg.Painting
	case "particle":
		return cfg.Particle
	default:
		return false
	}
}

// BuildBlocks builds the blocks texture folder
func BuildBlocks(texturePath string) (bool, error) {
	if !config.Cfg.Texture.Blocks {
		return false, nil
	}

	vanillaPath := filepath.Join(vanillaResourcePath, "blocks/")
	bt, err := NewBuildTexture(vanillaPath, texturePath)
	if err != nil {
		return false, err
	}

	outputPath, err := utils.TurnOutputPath(texturePath)
	if err != nil {
		return false, err
	}

	// carpet handling
	carpetWhitelist := config.Cfg.Whitelist.Blocks.Carpet
	woolWhitelist := config.Cfg.Whitelist.Blocks.Wool

	if carpetWhitelist != woolWhitelist {
		// carpet need to modify
		jsonSrc := "./resource/1.8.9/assets/minecraft/gray/models/block/carpet/"
		minecraftPath := utils.GetParentPath(outputPath, 2)
		jsonDst := filepath.Join(minecraftPath, "models", "block")
		if err := utils.CopyDir(jsonSrc, jsonDst); err != nil {
			log.Warn().Err(err).Msg("Failed to copy carpet json models")
		}

		wools := []string{
			"wool_colored_black.png", "wool_colored_blue.png", "wool_colored_brown.png",
			"wool_colored_cyan.png", "wool_colored_gray.png", "wool_colored_green.png",
			"wool_colored_light_blue.png", "wool_colored_lime.png", "wool_colored_magenta.png",
			"wool_colored_orange.png", "wool_colored_pink.png", "wool_colored_purple.png",
			"wool_colored_red.png", "wool_colored_silver.png", "wool_colored_white.png",
			"wool_colored_yellow.png",
		}

		pngDst := filepath.Join(outputPath, "gray", "carpet")

		if carpetWhitelist {
			// change wool but not carpet - keep carpet texture
			for _, wool := range wools {
				vanillaWool := filepath.Join(vanillaPath, wool)
				customWool := filepath.Join(texturePath, wool)

				var src string
				if _, err := os.Stat(customWool); err == nil {
					src = customWool
				} else {
					src = vanillaWool
				}
				if err := utils.CopyFile(src, pngDst); err != nil {
					log.Warn().Str("wool", wool).Err(err).Msg("Failed to copy wool texture")
				}
			}
		} else {
			// change carpet but not wool - grayscale carpet texture
			for _, wool := range wools {
				vanillaWool := filepath.Join(vanillaPath, wool)
				customWool := filepath.Join(texturePath, wool)

				var src string
				if _, err := os.Stat(customWool); err == nil {
					src = customWool
				} else {
					src = vanillaWool
				}

				img, err := utils.Build(src)
				if err != nil {
					log.Warn().Str("wool", wool).Err(err).Msg("Failed to build wool texture")
					continue
				}

				if err := os.MkdirAll(pngDst, 0755); err != nil {
					return false, err
				}
				dst := filepath.Join(pngDst, wool)
				if err := utils.SaveTo(img, dst); err != nil {
					log.Warn().Str("wool", wool).Err(err).Msg("Failed to save wool texture")
				}
			}
		}
	}

	bt.WhitelistCheck()

	checkList, err := bt.BuildTextureBase()
	if err != nil {
		return false, err
	}

	dynamicBlocks := []string{
		"fire_layer_0.png", "fire_layer_1.png", "lava_flow.png", "lava_still.png", "portal.png",
		"prismarine_rough.png", "sea_lantern.png", "water_flow.png", "water_still.png",
	}

	for _, item := range checkList {
		if err := utils.BuildVanillaFile(vanillaPath, texturePath, item); err != nil {
			log.Warn().Str("item", item).Err(err).Msg("Failed to build vanilla file")
		}
		// dynamic blocks need .mcmeta files support
		if contains(dynamicBlocks, item) {
			meta := item + ".mcmeta"
			metaFile := filepath.Join(vanillaPath, meta)
			metaDst := filepath.Join(outputPath, meta)
			if _, err := os.Stat(metaDst); os.IsNotExist(err) {
				if err := utils.CopyFile(metaFile, outputPath); err != nil {
					log.Warn().Str("meta", meta).Err(err).Msg("Failed to copy mcmeta file")
				}
			}
		}
	}

	return true, nil
}

// BuildColormap builds the colormap texture folder
func BuildColormap(texturePath string) (bool, error) {
	if !config.Cfg.Texture.Colormap {
		return false, nil
	}

	vanillaPath := filepath.Join(vanillaResourcePath, "colormap/")
	bt, err := NewBuildTexture(vanillaPath, texturePath)
	if err != nil {
		return false, err
	}

	checkList, err := bt.BuildTextureBase()
	if err != nil {
		return false, err
	}

	for _, item := range checkList {
		if err := utils.BuildVanillaFile(vanillaPath, texturePath, item); err != nil {
			log.Warn().Str("item", item).Err(err).Msg("Failed to build vanilla file")
		}
	}

	return true, nil
}

// BuildEffect builds the effect texture folder
func BuildEffect(texturePath string) (bool, error) {
	if !config.Cfg.Texture.Effect {
		return false, nil
	}

	vanillaPath := filepath.Join(vanillaResourcePath, "effect/")
	bt, err := NewBuildTexture(vanillaPath, texturePath)
	if err != nil {
		return false, err
	}

	checkList, err := bt.BuildTextureBase()
	if err != nil {
		return false, err
	}

	for _, item := range checkList {
		if err := utils.BuildVanillaFile(vanillaPath, texturePath, item); err != nil {
			log.Warn().Str("item", item).Err(err).Msg("Failed to build vanilla file")
		}
	}

	return true, nil
}

// BuildEntity builds the entity texture folder
func BuildEntity(texturePath string) (bool, error) {
	if !config.Cfg.Texture.Entity {
		return false, nil
	}

	vanillaPath := filepath.Join(vanillaResourcePath, "entity/")
	bt, err := NewBuildTexture(vanillaPath, texturePath)
	if err != nil {
		return false, err
	}

	bt.WhitelistCheck()

	checkList, err := bt.BuildTextureBase()
	if err != nil {
		return false, err
	}

	for _, item := range checkList {
		if strings.HasSuffix(strings.ToLower(item), ".png") {
			if err := utils.BuildVanillaFile(vanillaPath, texturePath, item); err != nil {
				log.Warn().Str("item", item).Err(err).Msg("Failed to build vanilla file")
			}
		} else {
			if err := utils.BuildVanillaDir(vanillaPath, texturePath, item); err != nil {
				log.Warn().Str("item", item).Err(err).Msg("Failed to build vanilla dir")
			}
		}
	}

	return true, nil
}

// BuildEnvironment builds the environment texture folder
func BuildEnvironment(texturePath string) (bool, error) {
	if !config.Cfg.Texture.Environment {
		return false, nil
	}

	vanillaPath := filepath.Join(vanillaResourcePath, "environment/")
	bt, err := NewBuildTexture(vanillaPath, texturePath)
	if err != nil {
		return false, err
	}

	bt.WhitelistCheck()

	checkList, err := bt.BuildTextureBase()
	if err != nil {
		return false, err
	}

	for _, item := range checkList {
		if err := utils.BuildVanillaFile(vanillaPath, texturePath, item); err != nil {
			log.Warn().Str("item", item).Err(err).Msg("Failed to build vanilla file")
		}
	}

	return true, nil
}

// BuildFont builds the font texture folder
func BuildFont(texturePath string) (bool, error) {
	if !config.Cfg.Texture.Font {
		return false, nil
	}

	vanillaPath := filepath.Join(vanillaResourcePath, "font/")
	bt, err := NewBuildTexture(vanillaPath, texturePath)
	if err != nil {
		return false, err
	}

	checkList, err := bt.BuildTextureBase()
	if err != nil {
		return false, err
	}

	for _, item := range checkList {
		if err := utils.BuildVanillaFile(vanillaPath, texturePath, item); err != nil {
			log.Warn().Str("item", item).Err(err).Msg("Failed to build vanilla file")
		}
	}

	return true, nil
}

// BuildGUI builds the GUI texture folder
func BuildGUI(texturePath string) (bool, error) {
	if !config.Cfg.Texture.Gui {
		return false, nil
	}

	vanillaPath := filepath.Join(vanillaResourcePath, "gui/")
	bt, err := NewBuildTexture(vanillaPath, texturePath)
	if err != nil {
		return false, err
	}

	bt.WhitelistCheck()

	checkList, err := bt.BuildTextureBase()
	if err != nil {
		return false, err
	}

	for _, item := range checkList {
		if strings.HasSuffix(strings.ToLower(item), ".png") {
			if err := utils.BuildVanillaFile(vanillaPath, texturePath, item); err != nil {
				log.Warn().Str("item", item).Err(err).Msg("Failed to build vanilla file")
			}
		} else {
			if err := utils.BuildVanillaDir(vanillaPath, texturePath, item); err != nil {
				log.Warn().Str("item", item).Err(err).Msg("Failed to build vanilla dir")
			}
		}
	}

	return true, nil
}

// BuildItems builds the items texture folder
func BuildItems(texturePath string) (bool, error) {
	if !config.Cfg.Texture.Items {
		return false, nil
	}

	vanillaPath := filepath.Join(vanillaResourcePath, "items/")
	bt, err := NewBuildTexture(vanillaPath, texturePath)
	if err != nil {
		return false, err
	}

	checkList, err := bt.BuildTextureBase()
	if err != nil {
		return false, err
	}

	for _, item := range checkList {
		if err := utils.BuildVanillaFile(vanillaPath, texturePath, item); err != nil {
			log.Warn().Str("item", item).Err(err).Msg("Failed to build vanilla file")
		}
	}

	return true, nil
}

// BuildMap builds the map texture folder
func BuildMap(texturePath string) (bool, error) {
	if !config.Cfg.Texture.Map {
		return false, nil
	}

	vanillaPath := filepath.Join(vanillaResourcePath, "map/")
	bt, err := NewBuildTexture(vanillaPath, texturePath)
	if err != nil {
		return false, err
	}

	checkList, err := bt.BuildTextureBase()
	if err != nil {
		return false, err
	}

	for _, item := range checkList {
		if err := utils.BuildVanillaFile(vanillaPath, texturePath, item); err != nil {
			log.Warn().Str("item", item).Err(err).Msg("Failed to build vanilla file")
		}
	}

	return true, nil
}

// BuildMisc builds the misc texture folder
func BuildMisc(texturePath string) (bool, error) {
	if !config.Cfg.Texture.Misc {
		return false, nil
	}

	vanillaPath := filepath.Join(vanillaResourcePath, "misc/")
	bt, err := NewBuildTexture(vanillaPath, texturePath)
	if err != nil {
		return false, err
	}

	bt.WhitelistCheck()

	checkList, err := bt.BuildTextureBase()
	if err != nil {
		return false, err
	}

	for _, item := range checkList {
		if err := utils.BuildVanillaFile(vanillaPath, texturePath, item); err != nil {
			log.Warn().Str("item", item).Err(err).Msg("Failed to build vanilla file")
		}
	}

	return true, nil
}

// BuildArmor builds the armor texture folder (models/armor)
func BuildArmor(texturePath string) (bool, error) {
	if !config.Cfg.Texture.Models {
		return false, nil
	}

	vanillaPath := filepath.Join(vanillaResourcePath, "models", "armor/")
	bt, err := NewBuildTexture(vanillaPath, texturePath)
	if err != nil {
		return false, err
	}

	checkList, err := bt.BuildTextureBase()
	if err != nil {
		return false, err
	}

	for _, item := range checkList {
		if err := utils.BuildVanillaFile(vanillaPath, texturePath, item); err != nil {
			log.Warn().Str("item", item).Err(err).Msg("Failed to build vanilla file")
		}
	}

	return true, nil
}

// BuildPainting builds the painting texture folder
func BuildPainting(texturePath string) (bool, error) {
	if !config.Cfg.Texture.Painting {
		return false, nil
	}

	vanillaPath := filepath.Join(vanillaResourcePath, "painting/")
	bt, err := NewBuildTexture(vanillaPath, texturePath)
	if err != nil {
		return false, err
	}

	checkList, err := bt.BuildTextureBase()
	if err != nil {
		return false, err
	}

	for _, item := range checkList {
		if err := utils.BuildVanillaFile(vanillaPath, texturePath, item); err != nil {
			log.Warn().Str("item", item).Err(err).Msg("Failed to build vanilla file")
		}
	}

	return true, nil
}

// BuildParticle builds the particle texture folder
func BuildParticle(texturePath string) (bool, error) {
	if !config.Cfg.Texture.Particle {
		return false, nil
	}

	vanillaPath := filepath.Join(vanillaResourcePath, "particle/")
	bt, err := NewBuildTexture(vanillaPath, texturePath)
	if err != nil {
		return false, err
	}

	bt.WhitelistCheck()

	checkList, err := bt.BuildTextureBase()
	if err != nil {
		return false, err
	}

	for _, item := range checkList {
		if err := utils.BuildVanillaFile(vanillaPath, texturePath, item); err != nil {
			log.Warn().Str("item", item).Err(err).Msg("Failed to build vanilla file")
		}
	}

	return true, nil
}

// Helper functions for base.go

func turnOutputPath(path string) (string, error) {
	return utils.TurnOutputPath(path)
}

func buildAnyway(path string) error {
	return utils.BuildAnyway(path)
}

func buildFile(path string) error {
	return utils.BuildFile(path)
}

func buildDir(path string) error {
	return utils.BuildDir(path)
}

func copyFile(src, dst string) error {
	return utils.CopyFile(src, dst)
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func removeFromSlice(slice []string, item string) []string {
	result := make([]string, 0, len(slice))
	for _, s := range slice {
		if s != item {
			result = append(result, s)
		}
	}
	return result
}

// buildFileWithCompare builds a file and saves it if different from original
func buildFileWithCompare(src string) error {
	orig, err := imaging.Open(src)
	if err != nil {
		return err
	}
	processed, err := utils.Build(src)
	if err != nil {
		return err
	}
	if !utils.CompareImages(orig, processed) {
		return utils.SaveFrom(processed, src)
	}
	return nil
}
