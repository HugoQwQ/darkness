package builder

import (
	"os"
	"path/filepath"

	"github.com/HugoQwQ/darkness/config"
	"github.com/HugoQwQ/darkness/utils"
)

// BuildOptiFineFolder builds all OptiFine (mcpatcher) files in the given path
func BuildOptiFineFolder(path string) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		name := entry.Name()
		folderPath := filepath.Join(path, name)

		switch name {
		case "sky", "colormap":
			if ok, err := BuildSky(folderPath); err != nil {
				return err
			} else if ok {
				continue
			}
		case "ctm":
			if ok, err := BuildCTM(folderPath); err != nil {
				return err
			} else if ok {
				continue
			}
		case "anim":
			if ok, err := BuildAnim(folderPath); err != nil {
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

// BuildSky builds the sky/colormap folder in mcpatcher
func BuildSky(texturePath string) (bool, error) {
	if !config.Cfg.Texture.Optifine.Sky {
		return false, nil
	}

	bof := NewBuildOptiFine(texturePath)
	if err := bof.BuildOptiFineBase(); err != nil {
		return false, err
	}

	return true, nil
}

// BuildCTM builds the CTM folder in mcpatcher
func BuildCTM(texturePath string) (bool, error) {
	if !config.Cfg.Texture.Blocks {
		return false, nil
	}

	if !config.Cfg.Texture.Optifine.Ctm {
		return false, nil
	}

	bof := NewBuildOptiFine(texturePath)

	checkList := []string{
		"carpet", "wood", "wool", "tnt", "glass", "stained_glass",
		"hardened_clay", "stained_hardened_clay",
	}

	bl := config.Cfg.Whitelist.Blocks
	for _, item := range checkList {
		switch item {
		case "carpet":
			if bl.Carpet {
				bof.WhitelistList = append(bof.WhitelistList, item)
			}
		case "wood":
			if bl.Wood {
				bof.WhitelistList = append(bof.WhitelistList, item)
			}
		case "wool":
			if bl.Wool {
				bof.WhitelistList = append(bof.WhitelistList, item)
			}
		case "tnt":
			if bl.Tnt {
				bof.WhitelistList = append(bof.WhitelistList, item)
			}
		case "glass":
			if bl.Glass {
				bof.WhitelistList = append(bof.WhitelistList, item)
			}
		case "stained_glass":
			if bl.StainedGlass {
				bof.WhitelistList = append(bof.WhitelistList, item)
			}
		case "hardened_clay":
			if bl.HardenedClay {
				bof.WhitelistList = append(bof.WhitelistList, item)
			}
		case "stained_hardened_clay":
			if bl.StainedHardenedClay {
				bof.WhitelistList = append(bof.WhitelistList, item)
			}
		}
	}

	if err := bof.BuildOptiFineBase(); err != nil {
		return false, err
	}

	return true, nil
}

// BuildAnim builds the anim folder in mcpatcher
func BuildAnim(texturePath string) (bool, error) {
	if !config.Cfg.Texture.Optifine.Anim {
		return false, nil
	}

	bof := NewBuildOptiFine(texturePath)
	if err := bof.BuildOptiFineBase(); err != nil {
		return false, err
	}

	return true, nil
}
