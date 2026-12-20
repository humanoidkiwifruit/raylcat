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

	// Dimms of overlap
	width := int32(math.Ceil(overlap.Right - overlap.Left))
	height := int32(math.Ceil(overlap.Top - overlap.Bottom))

	if width <= 0 || height <= 0 { // Edge case, literally
		return false
	}
	spriteACostume := spriteA.Costumes[spriteA.CostumeNumber-1]
	spriteBCostume := spriteB.Costumes[spriteB.CostumeNumber-1]

	spriteAAngleRad := (spriteA.Direction - 90) * (math.Pi / 180)
	spriteBAngleRad := (spriteB.Direction - 90) * (math.Pi / 180)

	spriteACos := math.Cos(spriteAAngleRad)
	spriteASin := math.Sin(spriteAAngleRad)

	spriteBCos := math.Cos(spriteBAngleRad)
	spriteBSin := math.Sin(spriteBAngleRad)

	spriteAScale := 2 / (spriteA.Size / 100)
	spriteBScale := 2 / (spriteB.Size / 100)

	for cartY := int(math.Floor(overlap.Bottom)); cartY < int(math.Ceil(overlap.Top)); cartY++ {
		for cartX := int(math.Floor(overlap.Left)); cartX < int(math.Ceil(overlap.Right)); cartX++ {
			spriteATexCartY := float64(cartY) - (spriteA.Y)
			spriteATexCartX := float64(cartX) - (spriteA.X)

			spriteBTexCartY := float64(cartY) - (spriteB.Y)
			spriteBTexCartX := float64(cartX) - (spriteB.X)

			spriteATexCartXRot := spriteATexCartX*(spriteACos) - spriteATexCartY*spriteASin
			spriteATexCartYRot := spriteATexCartX*spriteASin + spriteATexCartY*spriteACos

			spriteBTexCartXRot := spriteBTexCartX*spriteBCos - spriteBTexCartY*spriteBSin
			spriteBTexCartYRot := spriteBTexCartX*spriteBSin + spriteBTexCartY*spriteBCos

			spriteATexX := (float64(spriteACostume.Texture.Width) / 2) + spriteATexCartXRot*spriteAScale
			spriteATexY := (float64(spriteACostume.Texture.Height) / 2) - spriteATexCartYRot*spriteAScale

			spriteBTexX := (float64(spriteBCostume.Texture.Width) / 2) + spriteBTexCartXRot*spriteBScale
			spriteBTexY := (float64(spriteBCostume.Texture.Height) / 2) - spriteBTexCartYRot*spriteBScale

			if getColourFromSprite(spriteA, int(spriteATexX), int(spriteATexY)).A > 0 && getColourFromSprite(spriteB, int(spriteBTexX), int(spriteBTexY)).A > 0 {
				return true
			}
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
func getColourFromSprite(sprite *ScratchSprite, x int, y int) rl.Color {
	costume := sprite.Costumes[sprite.CostumeNumber-1]
	if x >= int(costume.Texture.Width) || y >= int(costume.Texture.Height) || y < 0 || x < 0 {
		// error in getting colour, this happened when we didn't have rotation in collision detection
		return rl.Blank
	}
	return costume.Colours[y*int(costume.Texture.Width)+x]
}
