package builder

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/HugoQwQ/darkness/config"
	"github.com/HugoQwQ/darkness/utils"
	"github.com/phuslu/log"
)

// NestCheck checks if a path only has one directory inside
// Returns the path of that directory if true, empty string otherwise
func NestCheck(path string) string {
	count := false
	resPath := ""

	entries, err := os.ReadDir(path)
	if err != nil {
		return ""
	}

	for _, entry := range entries {
		name := entry.Name()

		// ignore hidden items
		if strings.HasPrefix(name, ".") {
			continue
		}

		// should not have any files
		if !entry.IsDir() {
			return ""
		}

		// found dir
		if !count {
			count = true
			resPath = filepath.Join(path, name)
		} else {
			// found another dir while has counted one
			return ""
		}
	}

	// return the only directory's path
	return resPath
}

// BuildPack builds a single resource pack
func BuildPack(packPath string, isZip bool) error {
	packPathBackup := packPath

	log.Info().Str("path", packPath).Msg("Building pack...")

	// check for nested directory
	nestedPath := NestCheck(packPath)
	if nestedPath != "" {
		packPath = nestedPath
		log.Info().Str("path", packPath).Msg("Building nested dir...")
	}

	// build files in pack root, like pack.png and pack.mcmeta
	entries, err := os.ReadDir(packPath)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		filePath := filepath.Join(packPath, entry.Name())

		if entry.Name() == "pack.png" && config.Cfg.BuildCoverImage {
			if err := utils.BuildFile(filePath); err != nil {
				log.Warn().Str("file", filePath).Err(err).Msg("Failed to build pack.png")
			}
			continue
		}

		if err := utils.BuildAnyway(filePath); err != nil {
			log.Warn().Str("file", filePath).Err(err).Msg("Failed to build file")
		}
	}

	// try to get assets dir
	assetsPath := filepath.Join(packPath, "assets", "minecraft")
	if _, err := os.Stat(assetsPath); os.IsNotExist(err) {
		log.Error().Str("path", assetsPath).Msg("Invalid pack folder")
		return nil
	}

	// build assets/minecraft contents
	entries, err = os.ReadDir(assetsPath)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		name := entry.Name()
		folderPath := filepath.Join(assetsPath, name)

		switch name {
		case "textures":
			if err := BuildTextures(folderPath); err != nil {
				log.Warn().Err(err).Msg("Failed to build textures")
			}
			continue
		case "mcpatcher":
			if err := BuildOptiFineFolder(folderPath); err != nil {
				log.Warn().Err(err).Msg("Failed to build mcpatcher")
			}
			continue
		case "models":
			if err := BuildModels(folderPath); err != nil {
				log.Warn().Err(err).Msg("Failed to build models")
			}
			continue
		}

		// folders that never need to be greyed
		if err := utils.BuildAnyway(folderPath); err != nil {
			log.Warn().Str("folder", folderPath).Err(err).Msg("Failed to build folder")
		}
	}

	// Compress output
	outputPackPath, err := utils.TurnOutputPath(packPath)
	if err != nil {
		return err
	}
	if err := utils.Compress(outputPackPath); err != nil {
		log.Warn().Err(err).Msg("Failed to compress output")
	} else {
		log.Info().Msg("Compressed output files.")
	}

	// Delete previously decompressed dirs in the "input" folder
	if isZip {
		if err := utils.DeleteDir(packPathBackup); err != nil {
			log.Warn().Err(err).Msg("Failed to delete decompressed input dir")
		}
	}

	// Delete building dirs in the "output" folder
	if err := utils.DeleteDir(outputPackPath); err != nil {
		log.Warn().Err(err).Msg("Failed to delete output build dir")
	}

	log.Info().Msg("Cleared extra files.")

	return nil
}

// BuildAll builds all packs in the input folder
func BuildAll() error {
	packs, err := utils.GetPacks()
	if err != nil {
		return err
	}

	for _, pack := range packs {
		isZip := false
		packName := pack

		if strings.HasSuffix(strings.ToLower(pack), ".zip") {
			isZip = true
			packName = strings.TrimSuffix(pack, ".zip")
		}

		packPath := utils.GetPackPath(packName)

		if err := BuildPack(packPath, isZip); err != nil {
			log.Warn().Str("pack", packName).Err(err).Msg("Failed to build pack")
		}
	}

	log.Info().Msg("Done.")
	return nil
}