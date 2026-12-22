package dungeon

import (
	"github.com/derekwaters/pixelframework"
	"github.com/gopxl/pixel/v2/backends/opengl"
	"golang.org/x/image/colornames"
)


type DungeonRoomScene struct {
}

func (scene DungeonRoomScene) Init(game *pixelframework.PixelGameController) {
	
}

func (scene DungeonRoomScene) Render(game *pixelframework.PixelGameController, win *opengl.Window, dt float64) {
	win.Clear(colornames.Green)
}

func (scene DungeonRoomScene) HandleKey(game *pixelframework.PixelGameController, win *opengl.Window, dt float64) {
}

func (scene DungeonRoomScene) OnShowScene(game *pixelframework.PixelGameController) {
	
}