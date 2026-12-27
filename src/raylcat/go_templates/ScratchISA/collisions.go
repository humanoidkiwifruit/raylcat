package ScratchISA

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func pointHits(
	point rl.Vector2,
	sprite *ScratchSprite,
) bool {
	sprite_AABB := spriteAABB(sprite)
	cartX := float64(point.X)
	cartY := float64(point.Y)

	if cartX < sprite_AABB.Left || cartX > sprite_AABB.Right || cartY < sprite_AABB.Bottom || cartY > sprite_AABB.Top {
		return false
	}

	spriteCostume := sprite.Costumes[sprite.CostumeNumber-1]

	spriteAngleRad := (sprite.Direction - 90) * (math.Pi / 180)

	spriteCos := math.Cos(spriteAngleRad)
	spriteSin := math.Sin(spriteAngleRad)

	spriteScale := 2 / (sprite.Size / 100)

	spriteTexCartY := cartY - sprite.Y
	spriteTexCartX := cartX - sprite.X

	spriteTexCartXRot := spriteTexCartX*spriteCos - spriteTexCartY*spriteSin
	spriteTexCartYRot := spriteTexCartX*spriteSin + spriteTexCartY*spriteCos

	spriteTexX := (float64(spriteCostume.Texture.Width) / 2) + spriteTexCartXRot*spriteScale
	spriteTexY := (float64(spriteCostume.Texture.Height) / 2) - spriteTexCartYRot*spriteScale

	return getColourFromSprite(sprite, int(spriteTexX), int(spriteTexY)).A > 0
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
		spriteBTexCartY := float64(cartY) - (spriteB.Y)
		spriteATexCartY := float64(cartY) - (spriteA.Y)
		for cartX := int(math.Floor(overlap.Left)); cartX < int(math.Ceil(overlap.Right)); cartX++ {
			spriteATexCartX := float64(cartX) - (spriteA.X)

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
