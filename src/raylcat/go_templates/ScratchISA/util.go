package ScratchISA

import (
	"math"
	"slices"
	"time"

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
	PenOps                []PenOp
	LastTimerCheck        time.Time
}

type PenOpKind int

const (
	PenOpLine = iota
	PenOpClear
	PenOpStamp
)

type PenOp struct {
	Opcode PenOpKind
	//Line
	From   rl.Vector2
	To     rl.Vector2
	Colour rl.Color
	Size   float64
	//Stamp - we just copy the entire sprite struct for now. Could be optimised most likely
	Sprite ScratchSprite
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
	context.PenOps = slices.DeleteFunc(context.PenOps, func(op PenOp) bool { //Using deletefunc because it is the only method that isn't ugly as hell
		//fmt.Println("op: ", op)
		switch {
		case op.Opcode == PenOpStamp:
			DrawSprite(&op.Sprite)
		case op.Opcode == PenOpClear:
			rl.ClearBackground(rl.Blank)
		case op.Opcode == PenOpLine:
			if op.From == op.To {
				return true
			}
			rl.DrawCircleV(op.From, float32(op.Size)/2.0, op.Colour)
			rl.DrawCircleV(op.To, float32(op.Size)/2.0, op.Colour)
			rl.DrawLineEx(op.From, op.To, float32(op.Size), op.Colour)
		}
		return true

	})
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

// Convert sprite internal 0-100 HSV to rl.Color (rgb 0-255)
func PenDataToRGB(sprite *ScratchSprite) rl.Color {
	h := math.Mod(sprite.PenData.ColourH*3.6, 360)
	if h < 0 {
		h += 360
	}

	s := math.Max(0, math.Min(1, sprite.PenData.ColourS/100))
	v := math.Max(0, math.Min(1, sprite.PenData.ColourV/100))

	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c

	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}

	return rl.Color{
		R: uint8(math.Round((r + m) * 255)),
		G: uint8(math.Round((g + m) * 255)),
		B: uint8(math.Round((b + m) * 255)),
		A: 255,
	}
}

type AABB struct {
	Left   float64
	Right  float64
	Top    float64
	Bottom float64
}

func spriteAABB(sprite *ScratchSprite) AABB {
	tex := getActiveTexture(sprite)

	scale := sprite.Size / 100.0

	// Scratch uses double scale textures hence the 0.5
	halfW := float64(tex.Width) * 0.25 * scale
	halfH := float64(tex.Height) * 0.25 * scale

	angle := (sprite.Direction - 90) * math.Pi / 180.0 // radians
	cosAngle := math.Abs(math.Cos(angle))
	sinAngle := math.Abs(math.Sin(angle))

	// Calculate the rotated rectangle's half-extents.
	extentX := cosAngle*halfW + sinAngle*halfH
	extentY := sinAngle*halfW + cosAngle*halfH

	return AABB{
		Left:   sprite.X - extentX,
		Right:  sprite.X + extentX,
		Top:    sprite.Y + extentY,
		Bottom: sprite.Y - extentY,
	}
}

func doAABBsOverlap(a, b AABB) bool {
	return a.Left < b.Right &&
		a.Right > b.Left &&
		a.Top > b.Bottom &&
		a.Bottom < b.Top
}

func findOverlapRegion(a, b AABB) (AABB, bool) {
	if !doAABBsOverlap(a, b) {
		return AABB{}, false
	}
	region := AABB{
		Left:   math.Max(a.Left, b.Left),
		Right:  math.Min(a.Right, b.Right),
		Top:    math.Min(a.Top, b.Top),
		Bottom: math.Max(a.Bottom, b.Bottom),
	}
	return region, true
}
