package dungeon

import (
	"github.com/derekwaters/pixelframework"
	"golang.org/x/image/colornames"
)

func NewDungeonMenuData(controller *pixelframework.PixelGameController) pixelframework.PixelMenuData {
	options := []pixelframework.PixelMenuSelection{
		pixelframework.PixelMenuSelection_NewGame,
		pixelframework.PixelMenuSelection_About,
		pixelframework.PixelMenuSelection_Quit,
	}
	data := pixelframework.PixelMenuData{
		BackgroundColor: colornames.Midnightblue,
		MenuTextColor: colornames.Darkred,
		BackgroundImageTag: "menubg",
		MenuFontTag: "menu",
		TitleFontTag: "menutitle",
		MenuOptions: options,
		NewGameSceneName: "room",
		AboutSceneName: "debug",
	}
	return data
}
