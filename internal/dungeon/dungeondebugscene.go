package dungeon

import (
	"github.com/derekwaters/pixelframework"
	"github.com/gopxl/pixel/v2/backends/opengl"
	"golang.org/x/image/colornames"
)


type DungeonDebugScene struct {
}

func (scene DungeonDebugScene) Init(game *pixelframework.PixelGameController) {
	
}

func (scene DungeonDebugScene) Render(game *pixelframework.PixelGameController, win *opengl.Window, dt float64) {
	win.Clear(colornames.Blue)
}

func (scene DungeonDebugScene) HandleKey(game *pixelframework.PixelGameController, win *opengl.Window, dt float64) {
}

func (scene DungeonDebugScene) OnShowScene(game *pixelframework.PixelGameController) {
	
}