package builder

import (
	"strings"

	"github.com/HugoQwQ/darkness/config"
)

// Exist checks if an item is in the whitelist
func Exist(item string) bool {
	wl := config.Cfg.Whitelist

	// Blocks
	bl := wl.Blocks
	// ladder
	if strings.HasPrefix(item, "ladder") && bl.Ladder {
		return true
	}
	// wood
	if (strings.HasPrefix(item, "log") || strings.HasPrefix(item, "planks")) && bl.Wood {
		return true
	}
	// wool
	if strings.HasPrefix(item, "wool") && bl.Wool {
		return true
	}
	// end stone
	if strings.HasPrefix(item, "end_stone") && bl.EndStone {
		return true
	}
	// bed
	if strings.HasPrefix(item, "bed_") && bl.Bed {
		return true
	}
	// tnt
	if strings.HasPrefix(item, "tnt") && bl.Tnt {
		return true
	}
	// glass and glass pane
	if (item == "glass.png" || item == "glass_pane_top.png") && bl.Glass {
		return true
	}
	// stained-glass and stained-glass pane
	if strings.HasPrefix(item, "glass_") && item != "glass_pane_top.png" && bl.StainedGlass {
		return true
	}
	// portal
	if strings.HasPrefix(item, "portal") && bl.Portal {
		return true
	}
	// hardened clay
	if item == "hardened_clay.png" && bl.HardenedClay {
		return true
	}
	// stained hardened clay
	if strings.HasPrefix(item, "hardened_clay_") && bl.StainedHardenedClay {
		return true
	}
	// water
	if strings.HasPrefix(item, "water_flow") && bl.Water.Flow {
		return true
	}
	if strings.HasPrefix(item, "water_still") && bl.Water.Still {
		return true
	}
	// lava
	if strings.HasPrefix(item, "lava_flow") && bl.Lava.Flow {
		return true
	}
	if strings.HasPrefix(item, "lava_still") && bl.Lava.Still {
		return true
	}

	// Entity
	en := wl.Entity
	livings := []string{
		"alex.png", "bat.png", "blaze.png", "cat", "chicken.png", "cow", "creeper",
		"enderdragon", "enderman", "endermite.png", "ghast", "guardian.png",
		"guardian_beam.png", "guardian_elder.png", "horse", "iron_golem.png",
		"pig", "rabbit", "sheep", "silverfish.png", "skeleton", "slime",
		"snowman.png", "spider", "spider_eyes.png", "squid.png", "steve.png",
		"villager", "witch.png", "wither", "wolf", "zombie", "zombie_pigman.png",
	}
	for _, living := range livings {
		if item == living && en.Living {
			return true
		}
	}
	// armorstand
	if strings.HasPrefix(item, "armorstand") && en.Armorstand {
		return true
	}
	// arrow
	if strings.HasPrefix(item, "arrow") && en.Arrow {
		return true
	}
	// chest
	if strings.HasPrefix(item, "chest") && en.Chest {
		return true
	}
	// banner
	if strings.HasPrefix(item, "banner") && en.Banner {
		return true
	}
	// banner base
	if strings.HasPrefix(item, "banner_base") && en.BannerBase {
		return true
	}
	// beacon beam
	if strings.HasPrefix(item, "beacon_beam") && en.BeaconBeam {
		return true
	}
	// boat
	if strings.HasPrefix(item, "boat") && en.Boat {
		return true
	}
	// enchanting table book
	if strings.HasPrefix(item, "enchanting_table_book") && en.EnchantingTableBook {
		return true
	}
	// end portal
	if strings.HasPrefix(item, "end_portal") && en.EndPortal {
		return true
	}
	// endercrystal
	if strings.HasPrefix(item, "endercrystal") && en.Endercrystal {
		return true
	}
	// experience orb
	if strings.HasPrefix(item, "experience_orb") && en.ExperienceOrb {
		return true
	}
	// explosion particle
	if strings.HasPrefix(item, "explosion") && en.Explosion {
		return true
	}
	// lead-knot
	if strings.HasPrefix(item, "lead_knot") && en.LeadKnot {
		return true
	}
	// minecart
	if strings.HasPrefix(item, "minecart") && en.Minecart {
		return true
	}
	// sign
	if strings.HasPrefix(item, "sign") && en.Sign {
		return true
	}

	// Environment
	envir := wl.Environment
	// clouds
	if strings.HasPrefix(item, "clouds") && envir.Clouds {
		return true
	}
	// end sky
	if strings.HasPrefix(item, "end_sky") && envir.EndSky {
		return true
	}
	// moon
	if strings.HasPrefix(item, "moon") && envir.Moon {
		return true
	}
	// rain
	if strings.HasPrefix(item, "rain") && envir.Rain {
		return true
	}
	// snow
	if strings.HasPrefix(item, "snow") && envir.Snow {
		return true
	}
	// sun
	if strings.HasPrefix(item, "sun") && envir.Sun {
		return true
	}

	// GUI
	gu := wl.Gui
	// achievement
	if strings.HasPrefix(item, "achievement") && gu.Achievement {
		return true
	}
	// book
	if strings.HasPrefix(item, "book") && gu.Book {
		return true
	}
	// container
	if strings.HasPrefix(item, "container") && gu.Container {
		return true
	}
	// demo background
	if strings.HasPrefix(item, "demo_background") && gu.DemoBackground {
		return true
	}
	// icons
	if strings.HasPrefix(item, "icons") && gu.Icons {
		return true
	}
	// options background
	if strings.HasPrefix(item, "options_background") && gu.OptionsBackground {
		return true
	}
	// preset world icon for new world generation
	if strings.HasPrefix(item, "presets") && gu.Presets {
		return true
	}
	// selection arrow in resource pack menu
	if strings.HasPrefix(item, "resource_packs") && gu.ResourcePacks {
		return true
	}
	// server selections
	if strings.HasPrefix(item, "server_selection") && gu.ServerSelection {
		return true
	}
	// spectator widgets
	if strings.HasPrefix(item, "spectator_widgets") && gu.SpectatorWidgets {
		return true
	}
	// stream indicator
	if strings.HasPrefix(item, "stream_indicator") && gu.StreamIndicator {
		return true
	}
	// title text and background image
	if strings.HasPrefix(item, "title") && gu.Title {
		return true
	}
	// widgets
	if strings.HasPrefix(item, "widgets") && gu.Widgets {
		return true
	}

	// Misc
	mi := wl.Misc
	// enchanted item glint
	if strings.HasPrefix(item, "enchanted_item_glint") && mi.EnchantedItemGlint {
		return true
	}
	// force-field
	if strings.HasPrefix(item, "forcefield") && mi.Forcefield {
		return true
	}
	// pumpkin-blur
	if strings.HasPrefix(item, "pumpkinblur") && mi.Pumpkinblur {
		return true
	}
	// dark shadow under entities
	if strings.HasPrefix(item, "shadow") && mi.Shadow {
		return true
	}
	// color fog while player is under the water, vanilla is light blue
	if strings.HasPrefix(item, "underwater") && mi.Underwater {
		return true
	}
	// unknown pack icon
	if strings.HasPrefix(item, "unknown_pack") && mi.UnknownPack {
		return true
	}
	// unknown server icon
	if strings.HasPrefix(item, "unknown_server") && mi.UnknownServer {
		return true
	}
	// black vignette effect around the screen
	if strings.HasPrefix(item, "vignette") && mi.Vignette {
		return true
	}

	// Particle
	pa := wl.Particle
	// footprint
	if strings.HasPrefix(item, "footprint") && pa.Footprint {
		return true
	}
	// most of the vanilla particles
	if strings.HasPrefix(item, "particles") && pa.Particles {
		return true
	}

	return false
}