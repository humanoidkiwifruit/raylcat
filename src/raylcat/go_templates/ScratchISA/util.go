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
type SpritesCollisionRequest struct {
	SpriteA  *ScratchSprite
	SpriteB  *ScratchSprite
	Response chan bool
}

type PointCollisionRequest struct {
	Point    rl.Vector2
	Sprite   *ScratchSprite
	Response chan bool
}

type CollisionRequest struct {
	Sprites *SpritesCollisionRequest
	Point   *PointCollisionRequest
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

func DrawSpritesAndStage(context *Context) {
	rl.ClearBackground(rl.White)
	DrawStage(context.Stage)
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
