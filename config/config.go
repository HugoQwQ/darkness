package config

import (
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

type Config struct {
	Brightness      float64         `toml:"brightness"`
	BuildCoverImage bool            `toml:"build_cover_image"`
	Texture         TextureConfig   `toml:"texture"`
	Whitelist       WhitelistConfig `toml:"whitelist"`
	Isolate         bool            `toml:"isolate"`
}

type TextureConfig struct {
	Blocks      bool           `toml:"blocks"`
	Colormap    bool           `toml:"colormap"`
	Effect      bool           `toml:"effect"`
	Entity      bool           `toml:"entity"`
	Environment bool           `toml:"environment"`
	Font        bool           `toml:"font"`
	Gui         bool           `toml:"gui"`
	Items       bool           `toml:"items"`
	Misc        bool           `toml:"misc"`
	Map         bool           `toml:"map"`
	Models      bool           `toml:"models"`
	Painting    bool           `toml:"painting"`
	Particle    bool           `toml:"particle"`
	Optifine    OptifineConfig `toml:"optifine"`
}

type OptifineConfig struct {
	Sky  bool `toml:"sky"`
	Anim bool `toml:"anim"`
	Ctm  bool `toml:"ctm"`
}

type WhitelistConfig struct {
	Blocks      BlocksWhitelist      `toml:"blocks"`
	Entity      EntityWhitelist      `toml:"entity"`
	Environment EnvironmentWhitelist `toml:"environment"`
	Gui         GuiWhitelist         `toml:"gui"`
	Misc        MiscWhitelist        `toml:"misc"`
	Particle    ParticleWhitelist    `toml:"particle"`
}

type BlocksWhitelist struct {
	Carpet              bool           `toml:"carpet"`
	Ladder              bool           `toml:"ladder"`
	Wood                bool           `toml:"wood"`
	Wool                bool           `toml:"wool"`
	EndStone            bool           `toml:"end_stone"`
	Bed                 bool           `toml:"bed"`
	Tnt                 bool           `toml:"tnt"`
	Glass               bool           `toml:"glass"`
	StainedGlass        bool           `toml:"stained_glass"`
	Portal              bool           `toml:"portal"`
	HardenedClay        bool           `toml:"hardened_clay"`
	StainedHardenedClay bool           `toml:"stained_hardened_clay"`
	Water               WaterWhitelist `toml:"water"`
	Lava                LavaWhitelist  `toml:"lava"`
}

type WaterWhitelist struct {
	Flow  bool `toml:"flow"`
	Still bool `toml:"still"`
}

type LavaWhitelist struct {
	Flow  bool `toml:"flow"`
	Still bool `toml:"still"`
}

type EntityWhitelist struct {
	Living              bool `toml:"living"`
	Armorstand          bool `toml:"armorstand"`
	Arrow               bool `toml:"arrow"`
	Chest               bool `toml:"chest"`
	Banner              bool `toml:"banner"`
	BannerBase          bool `toml:"banner_base"`
	BeaconBeam          bool `toml:"beacon_beam"`
	Boat                bool `toml:"boat"`
	EnchantingTableBook bool `toml:"enchanting_table_book"`
	EndPortal           bool `toml:"end_portal"`
	Endercrystal        bool `toml:"endercrystal"`
	ExperienceOrb       bool `toml:"experience_orb"`
	Explosion           bool `toml:"explosion"`
	LeadKnot            bool `toml:"lead_knot"`
	Minecart            bool `toml:"minecart"`
	Sign                bool `toml:"sign"`
}

type EnvironmentWhitelist struct {
	Clouds bool `toml:"clouds"`
	EndSky bool `toml:"end_sky"`
	Moon   bool `toml:"moon"`
	Rain   bool `toml:"rain"`
	Snow   bool `toml:"snow"`
	Sun    bool `toml:"sun"`
}

type GuiWhitelist struct {
	Achievement       bool `toml:"achievement"`
	Book              bool `toml:"book"`
	Container         bool `toml:"container"`
	DemoBackground    bool `toml:"demo_background"`
	Icons             bool `toml:"icons"`
	OptionsBackground bool `toml:"options_background"`
	Presets           bool `toml:"presets"`
	ResourcePacks     bool `toml:"resource_packs"`
	ServerSelection   bool `toml:"server_selection"`
	SpectatorWidgets  bool `toml:"spectator_widgets"`
	StreamIndicator   bool `toml:"stream_indicator"`
	Title             bool `toml:"title"`
	Widgets           bool `toml:"widgets"`
}

type MiscWhitelist struct {
	EnchantedItemGlint bool `toml:"enchanted_item_glint"`
	Forcefield         bool `toml:"forcefield"`
	Pumpkinblur        bool `toml:"pumpkinblur"`
	Shadow             bool `toml:"shadow"`
	Underwater         bool `toml:"underwater"`
	UnknownPack        bool `toml:"unknown_pack"`
	UnknownServer      bool `toml:"unknown_server"`
	Vignette           bool `toml:"vignette"`
}

type ParticleWhitelist struct {
	Footprint bool `toml:"footprint"`
	Particles bool `toml:"particles"`
}

var Cfg Config

func LoadConfig() error {
	wdPath, err := os.Getwd()
	if err != nil {
		return err
	}
	configPath := filepath.Join(wdPath, "config.toml")

	configData, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}

	if err := toml.Unmarshal(configData, &Cfg); err != nil {
		return err
	}

	return nil
}
