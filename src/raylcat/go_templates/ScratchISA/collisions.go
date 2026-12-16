package ScratchISA

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var SpriteSpriteCollisionsRenderTarget rl.RenderTexture2D //For use in sprite-sprite collisions
var SpriteSpriteColTargetWidth int32
var SpriteSpriteColTargetHeight int32

var PointCollisionsRenderTarget rl.RenderTexture2D //For use in point collisions
var magentaShader rl.Shader                        //Shader to render sprites using when doing collisions
var redShader rl.Shader                            //Shader to draw the
var greenShader rl.Shader

type drawMode int

const (
	//Draw everything and shade a sprite
	shadedSprite = iota
	//Draw everything and shade the stage
	shadedStage
)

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

// Set up and allocate everything needed for collisions. Remember to call CloseCollisions()
func InitCollisions() {
	PointCollisionsRenderTarget = rl.LoadRenderTexture(int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()))
	SpriteSpriteCollisionsRenderTarget = rl.LoadRenderTexture(1, 1)
	magentaShader = rl.LoadShader("", "perfectmagenta.frag")
	redShader = rl.LoadShader("", "redshader.frag")
	greenShader = rl.LoadShader("", "greenshader.frag")
}

// Deconstruct everything needed for collisions
func CloseCollisions() {
	rl.UnloadShader(magentaShader)
	rl.UnloadShader(redShader)
	rl.UnloadShader(greenShader)
	rl.UnloadRenderTexture(SpriteSpriteCollisionsRenderTarget)
	rl.UnloadRenderTexture(PointCollisionsRenderTarget)
}

func ProcessCollisionRequest(context *Context, req CollisionRequest) {
	if req.Point != nil { //It's a point collision request
		result := pointHits(context, rl.Vector2{X: req.Point.Point.X, Y: req.Point.Point.Y}, shadedSprite, req.Point.Sprite)
		req.Point.Response <- result
	}
	if req.Sprites != nil { //It's a sprite-sprite collision request
		result := spritesCollide(req.Sprites.SpriteA, req.Sprites.SpriteB)
		req.Sprites.Response <- result

	}
}

// /Point collides with sprite, with drawing mode
func pointHits(
	context *Context,
	point rl.Vector2,
	mode drawMode,
	sprite *ScratchSprite,
) bool {
	x, y := ScratchCoordsToScreenCoords(point.X, point.Y)

	img := drawToCollisionTarget(context, sprite, mode)
	defer rl.UnloadImage(img)

	screenY := int32(rl.GetScreenHeight() - 1 - int(y))
	pointColour := rl.GetImageColor(*img, int32(x), screenY)

	return pointColour == rl.Magenta
}

func spritesCollide(spriteA, spriteB *ScratchSprite) bool {
	spriteA_AABB, spriteB_AABB := spriteAABB(spriteA), spriteAABB(spriteB)
	overlap, ok := findOverlapRegion(spriteA_AABB, spriteB_AABB)
	if !ok {
		return false
	}

	width := int32(math.Ceil(overlap.Right - overlap.Left))
	height := int32(math.Ceil(overlap.Top - overlap.Bottom))
	if width <= 0 || height <= 0 {
		return false
	}
	ensureSpriteSpriteCollisionTargetSize(width, height)
	rl.BeginTextureMode(SpriteSpriteCollisionsRenderTarget) //Draw to the shared target

	{
		rl.ClearBackground(rl.Blank)

		rl.BeginShaderMode(redShader) //Draw the first sprite on the red channel
		{
			offsetX := -float64(rl.GetScreenWidth())/2 - overlap.Left
			offsetY := overlap.Top - float64(rl.GetScreenHeight())/2

			drawSpriteOffset(spriteA, float64(offsetX), float64(offsetY))
		}
		rl.EndShaderMode()

		rl.BeginBlendMode(rl.BlendAdditive) //Draw the second sprite such that it adds to the channels rather than tinting
		{
			rl.BeginShaderMode(greenShader) //Draw in green channel
			{
				offsetX := -float64(rl.GetScreenWidth())/2 - overlap.Left
				offsetY := overlap.Top - float64(rl.GetScreenHeight())/2

				drawSpriteOffset(spriteB, float64(offsetX), float64(offsetY))
			}
			rl.EndShaderMode()
		}
		rl.EndBlendMode()
	}
	rl.EndTextureMode()

	img := rl.LoadImageFromTexture(SpriteSpriteCollisionsRenderTarget.Texture)
	defer rl.UnloadImage(img)

	pixels := rl.LoadImageColors(img)
	defer rl.UnloadImageColors(pixels)
	for _, pix := range pixels {

		if pix.R == 255 && pix.G == 255 {
			return true
		}
	}
	return false //No collision
}

// Stamp a sprite or the stage onto a magenta background. *Only for use by point collisions*
func drawToCollisionTarget(
	context *Context,
	sprite *ScratchSprite,
	mode drawMode,
) *rl.Image {
	rl.BeginTextureMode(PointCollisionsRenderTarget)

	switch mode {
	case shadedSprite: //Shade a sprites
		drawSpritesAndStageWithShadedSprite(context, sprite)

	case shadedStage: //Shade the stage
		drawShadedStageWithSprites(context)
	default:
		fmt.Println("bad input to drawToCollisionTarget")
	}

	rl.EndTextureMode()

	return rl.LoadImageFromTexture(PointCollisionsRenderTarget.Texture)
}

func drawSpritesAndStageWithShadedSprite(
	context *Context,
	shadedSprite *ScratchSprite,
) {
	rl.ClearBackground(rl.White)
	DrawStage(context.Stage)

	for _, sprite := range context.OrderedRender {
		if sprite == shadedSprite {
			rl.BeginShaderMode(magentaShader)
			DrawSprite(sprite)
			rl.EndShaderMode()
		} else {
			DrawSprite(sprite)
		}
	}
}

func drawShadedStageWithSprites(context *Context) {
	rl.ClearBackground(rl.White)

	rl.BeginShaderMode(magentaShader)
	DrawStage(context.Stage)
	rl.EndShaderMode()

	for _, sprite := range context.OrderedRender {
		DrawSprite(sprite)
	}
}

func ensureSpriteSpriteCollisionTargetSize(w, h int32) {
	if SpriteSpriteColTargetWidth == w && SpriteSpriteColTargetHeight == h {
		return
	} else {
		rl.UnloadRenderTexture(SpriteSpriteCollisionsRenderTarget)
		SpriteSpriteCollisionsRenderTarget = rl.LoadRenderTexture(
			w,
			h,
		)
		SpriteSpriteColTargetWidth = w
		SpriteSpriteColTargetHeight = h
		return
	}
}
