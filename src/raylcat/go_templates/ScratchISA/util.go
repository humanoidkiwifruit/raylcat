package ScratchISA

import (
	"math"

	"github.com/davecgh/go-spew/spew"
	rl "github.com/gen2brain/raylib-go/raylib"
)

var key_mappings map[string]int32 = map[string]int32{
	"left arrow":  rl.KeyLeft,
	"right arrow": rl.KeyRight,
	"up arrow":    rl.KeyUp,
	"down arrow":  rl.KeyDown,
	"space":       rl.KeySpace,
	"a":           rl.KeyA,
	"b":           rl.KeyB,
	"c":           rl.KeyC,
	"d":           rl.KeyD,
	"e":           rl.KeyE,
	"f":           rl.KeyF,
	"g":           rl.KeyG,
	"h":           rl.KeyH,
	"i":           rl.KeyI,
	"j":           rl.KeyJ,
	"k":           rl.KeyK,
	"l":           rl.KeyL,
	"m":           rl.KeyM,
	"n":           rl.KeyN,
	"o":           rl.KeyO,
	"p":           rl.KeyP,
	"q":           rl.KeyQ,
	"r":           rl.KeyR,
	"s":           rl.KeyS,
	"t":           rl.KeyT,
	"u":           rl.KeyU,
	"v":           rl.KeyV,
	"w":           rl.KeyW,
	"x":           rl.KeyX,
	"y":           rl.KeyY,
	"z":           rl.KeyZ,
}

type Context struct {
	Sprites               map[string]*ScratchSprite
	Stage                 *ScratchStage
	Timer                 float64 //timer needs to be updated in the main loop
	RunningScriptControls []ScratchScriptControl
	CollisionRequests     chan CollisionRequest
	OrderedRender         []*ScratchSprite
}

var penLayerRenderTarget rl.RenderTexture2D

func LoadPenLayer() {
	penLayerRenderTarget = rl.LoadRenderTexture(int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()))
}
func UnloadPenLayer() {
	rl.UnloadRenderTexture(penLayerRenderTarget)
}

func DrawPenLayer(context *Context) {
	rl.BeginTextureMode(penLayerRenderTarget)
	for _, sprite := range context.Sprites {
		if sprite.PenData.WantsToClear {
			rl.ClearBackground(rl.Blank)
			sprite.PenData.WantsToClear = false
			continue
		}
		if !sprite.PenData.Down {
			continue
		}

		starting_screen_x, starting_screen_y := ScratchCoordsToScreenCoords(float32(sprite.PenData.XPositionLastFrame), float32(sprite.PenData.YPositionLastFrame))
		starting_vec := rl.Vector2{X: starting_screen_x, Y: starting_screen_y}

		ending_screen_x, ending_screen_y := ScratchCoordsToScreenCoords(float32(sprite.X), float32(sprite.Y))
		ending_vec := rl.Vector2{X: ending_screen_x, Y: ending_screen_y}
		rl.DrawLineEx(starting_vec, ending_vec, float32(sprite.PenData.Size), scratchHSVToRGB(float64(sprite.PenData.ColourH), float64(sprite.PenData.ColourS), float64(sprite.PenData.ColourV)))

		sprite.PenData.YPositionLastFrame = sprite.Y
		sprite.PenData.XPositionLastFrame = sprite.X

		if sprite.PenData.WantsToStamp {
			DrawSprite(sprite)
			sprite.PenData.WantsToStamp = false
		}
	}
	rl.EndTextureMode()

	sourceRec := rl.NewRectangle(
		0,
		0,
		float32(penLayerRenderTarget.Texture.Width),
		-float32(penLayerRenderTarget.Texture.Height),
	)
	destRec := rl.NewRectangle(0, 0, float32(rl.GetScreenWidth()), float32(rl.GetRenderHeight()))

	rl.DrawTexturePro(penLayerRenderTarget.Texture, sourceRec, destRec, rl.NewVector2(0, 0), 0, rl.White)

}

func GetVariableValue(
	target ScratchTarget,
	context *Context,
	variable string,
) ScratchValue {
	if val, ok := target.GetVariables()[variable]; ok {
		return val
	}

	return context.Stage.GetVariables()[variable]
}

func setVariableValue(
	target ScratchTarget,
	context *Context,
	variable string,
	value ScratchValue,
) {
	if _, ok := target.GetVariables()[variable]; ok {
		target.GetVariables()[variable] = value
		return
	}

	context.Stage.GetVariables()[variable] = value
}

// Uses scratch indexes
func GetListItem(
	target ScratchTarget,
	context *Context,
	list string,
	index int,
) ScratchValue {
	if val, ok := target.GetLists()[list]; ok {
		return val[index-1]
	}

	return context.Stage.GetLists()[list][index-1]
}

func getList(
	target ScratchTarget,
	context *Context,
	list string,
) []ScratchValue {
	if val, ok := target.GetLists()[list]; ok {
		return val
	}

	return context.Stage.GetLists()[list]
}

func setList(
	target ScratchTarget,
	context *Context,
	list string,
	value []ScratchValue,
) {
	if _, ok := target.GetLists()[list]; ok {
		target.GetLists()[list] = value
		return
	}

	context.Stage.GetLists()[list] = value
}

func ScreenCoordsToScratchCoords(x, y float32) (float32, float32) {
	scratchX := x - float32(rl.GetScreenWidth())/2
	scratchY := float32(rl.GetScreenHeight())/2 - y
	return scratchX, scratchY
}

func ScratchCoordsToScreenCoords(x, y float32) (float32, float32) {
	screenWidth := float32(rl.GetScreenWidth())
	screenHeight := float32(rl.GetScreenHeight())

	centreHeight := screenHeight / 2
	centreWidth := (screenWidth / 2)

	screenX := centreWidth + x
	screenY := centreHeight - y

	return screenX, screenY
}

func DrawSprites(context *Context) {
	for _, sprite := range context.OrderedRender {
		DrawSprite(sprite)
	}
}

func UpdateTimer(context *Context) {
	context.Timer += float64(rl.GetFrameTime())
}

func valueIsInteger(v ScratchValue) bool {
	return (!math.IsNaN(v.NumberValue) && !math.IsInf(v.NumberValue, 0) && v.NumberValue == math.Trunc(v.NumberValue))
}

func valueIsPositiveInteger(v ScratchValue) bool {
	return v.NumberValue >= 1 && valueIsInteger(v)
}

func validListIndex(target ScratchTarget, context *Context, list ScratchValue, index ScratchValue) bool {
	return valueIsPositiveInteger(index) && !biggerThanLengthOfList(target, context, list, index)
}
func biggerThanLengthOfList(target ScratchTarget, context *Context, list ScratchValue, index ScratchValue) bool {
	return (index.NumberValue) > float64(len(getList(target, context, list.StringValue)))
}

func DrawContext(context *Context) {
	result := spew.Sdump(context)
	rl.DrawText(result, 0, 0, 10, rl.Red)
}

func scratchHSVToRGB(h, s, v float64) rl.Color {
	// Normalize hue to [0, 360)
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}

	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60.0, 2)-1))
	m := v - c

	var rPrime, gPrime, bPrime float64

	switch {
	case h >= 0 && h < 60:
		rPrime, gPrime, bPrime = c, x, 0
	case h >= 60 && h < 120:
		rPrime, gPrime, bPrime = x, c, 0
	case h >= 120 && h < 180:
		rPrime, gPrime, bPrime = 0, c, x
	case h >= 180 && h < 240:
		rPrime, gPrime, bPrime = 0, x, c
	case h >= 240 && h < 300:
		rPrime, gPrime, bPrime = x, 0, c
	case h >= 300 && h < 360:
		rPrime, gPrime, bPrime = c, 0, x
	}

	r := uint8(math.Round((rPrime + m) * 255))
	g := uint8(math.Round((gPrime + m) * 255))
	b := uint8(math.Round((bPrime + m) * 255))

	return rl.Color{R: r, G: g, B: b, A: 255}
}
