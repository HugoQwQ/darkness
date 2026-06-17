package builder

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// BuildTexture is the base structure for texture builders
type BuildTexture struct {
	VanillaPath   string
	ResourcePath  string
	VanillaList   []string
	OutputPath    string
	WhitelistList []string
}

// NewBuildTexture creates a new BuildTexture instance
func NewBuildTexture(vanillaPath, texturePath string) (*BuildTexture, error) {
	vanillaList, err := readListFile(filepath.Join(vanillaPath, "list.dat"))
	if err != nil {
		return nil, err
	}

	outputPath, err := turnOutputPath(texturePath)
	if err != nil {
		return nil, err
	}

	return &BuildTexture{
		VanillaPath:   vanillaPath,
		ResourcePath:  texturePath,
		VanillaList:   vanillaList,
		OutputPath:    outputPath,
		WhitelistList: []string{},
	}, nil
}

// readListFile reads the list.dat file and returns the list of items
func readListFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var list []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if line != "" {
			list = append(list, line)
		}
	}
	return list, scanner.Err()
}

// WhitelistCheck removes items from vanillaList that are in the whitelist
func (bt *BuildTexture) WhitelistCheck() {
	var filtered []string
	for _, t := range bt.VanillaList {
		if !Exist(t) {
			filtered = append(filtered, t)
		}
	}
	bt.VanillaList = filtered
}

// BuildTextureBase performs the base texture build logic
func (bt *BuildTexture) BuildTextureBase() ([]string, error) {
	checkList := bt.VanillaList

	// parent dir exist but child not
	if _, err := os.Stat(bt.ResourcePath); os.IsNotExist(err) {
		return checkList, nil
	}

	// dir exist but empty
	entries, err := os.ReadDir(bt.ResourcePath)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return checkList, nil
	}

	for _, entry := range entries {
		name := entry.Name()
		fullPath := filepath.Join(bt.ResourcePath, name)

		// files need to keep (whitelist, custom files, or mcmeta files)
		if !contains(checkList, name) {
			if err := buildAnyway(fullPath); err != nil {
				return nil, err
			}
			continue
		}

		if !entry.IsDir() && strings.HasSuffix(strings.ToLower(name), ".png") {
			if err := buildFile(fullPath); err != nil {
				return nil, err
			}
			checkList = removeFromSlice(checkList, name)
		} else if entry.IsDir() {
			if err := buildDir(fullPath); err != nil {
				return nil, err
			}
			checkList = removeFromSlice(checkList, name)
		}
	}

	return checkList, nil
}

// BuildOptiFine is the base structure for OptiFine builders
type BuildOptiFine struct {
	ResourcePath  string
	WhitelistList []string
}

// NewBuildOptiFine creates a new BuildOptiFine instance
func NewBuildOptiFine(resourcePath string) *BuildOptiFine {
	return &BuildOptiFine{
		ResourcePath:  resourcePath,
		WhitelistList: []string{},
	}
}

// BuildOptiFineBase performs the base OptiFine build logic
func (bof *BuildOptiFine) BuildOptiFineBase() error {
	entries, err := os.ReadDir(bof.ResourcePath)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		name := entry.Name()
		fullPath := filepath.Join(bof.ResourcePath, name)

		if !contains(bof.WhitelistList, name) {
			if !entry.IsDir() && strings.HasSuffix(strings.ToLower(name), ".png") {
				if err := buildFile(fullPath); err != nil {
					return err
				}
				continue
			} else if entry.IsDir() {
				if err := buildDir(fullPath); err != nil {
					return err
				}
				continue
			}
		}

		// files need to keep
		if err := buildAnyway(fullPath); err != nil {
			return err
		}
	}

	return nil
}

// BuildModel is the base structure for model builders
type BuildModel struct {
	VanillaPath  string
	ResourcePath string
	VanillaList  []string
	OutputPath   string
}

// NewBuildModel creates a new BuildModel instance
func NewBuildModel(vanillaPath, jsonPath string) (*BuildModel, error) {
	vanillaList, err := readListFile(filepath.Join(vanillaPath, "list.dat"))
	if err != nil {
		return nil, err
	}

	outputPath, err := turnOutputPath(jsonPath)
	if err != nil {
		return nil, err
	}

	return &BuildModel{
		VanillaPath:  vanillaPath,
		ResourcePath: jsonPath,
		VanillaList:  vanillaList,
		OutputPath:   outputPath,
	}, nil
}

// BuildModelBase performs the base model build logic
func (bm *BuildModel) BuildModelBase() error {
	entries, err := os.ReadDir(bm.ResourcePath)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		fullPath := filepath.Join(bm.ResourcePath, entry.Name())
		outputItemPath, err := turnOutputPath(fullPath)
		if err != nil {
			return err
		}

		if _, err := os.Stat(outputItemPath); os.IsNotExist(err) {
			if err := copyFile(fullPath, bm.OutputPath); err != nil {
				return err
			}
		}
	}

	return nil
}