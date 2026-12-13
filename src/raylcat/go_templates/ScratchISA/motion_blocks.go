package ScratchISA

import (
	"math"
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func clampDirection(direction float64) float64 { //Directions in scratch are always between 180 and -180. We need to replicate this behaviour to stay consistent
	newDirection := direction
	for newDirection > 180 {
		newDirection -= 360
	}
	for newDirection < -180 {
		newDirection += 360
	}
	return newDirection
}

func Motion_movesteps(context *Context, sprite *ScratchSprite, steps ScratchValue) {
	spriteDirectionRad := (90 - sprite.Direction) * math.Pi / 180

	NewX := sprite.X + steps.NumberValue*math.Cos(spriteDirectionRad)
	NewY := sprite.Y + steps.NumberValue*math.Sin(spriteDirectionRad)

	moveSpriteWithPenLogging(context, sprite, NewX, NewY)
}

func Motion_turnright(sprite *ScratchSprite, degrees ScratchValue) {
	sprite.Direction = clampDirection(sprite.Direction + degrees.NumberValue)
}

func Motion_turnleft(sprite *ScratchSprite, degrees ScratchValue) {
	sprite.Direction = clampDirection(sprite.Direction - degrees.NumberValue)
}

func Motion_goto(context *Context, sprite *ScratchSprite, to ScratchValue) {
	NewX, NewY := 0.0, 0.0
	switch to.StringValue {
	case "_mouse_":
		NewX = Sensing_mousex().NumberValue
		NewY = Sensing_mousey().NumberValue
	case "_random_":
		NewX = float64(-240 + rand.N(240-(-240)+1))
		NewY = float64(-180 + rand.N(180-(-180)+1))
	default:
		NewX = context.Sprites[to.StringValue].X
		NewY = context.Sprites[to.StringValue].Y
	}
	moveSpriteWithPenLogging(context, sprite, NewX, NewY)
}
func Motion_gotoxy(context *Context, sprite *ScratchSprite, x, y ScratchValue) {
	moveSpriteWithPenLogging(context, sprite, x.NumberValue, y.NumberValue)
}

func Motion_pointindirection(sprite *ScratchSprite, direction ScratchValue) {
	sprite.Direction = clampDirection(direction.NumberValue)
}

func Motion_pointtowards(context *Context, sprite *ScratchSprite, towards ScratchValue) {
	if towards.StringValue == "_mouse_" {
		diff_x := Sensing_mousex().NumberValue - sprite.X
		diff_y := Sensing_mousey().NumberValue - sprite.Y
		radians := math.Atan2(diff_x, diff_y)
		degrees := radians * (180 / math.Pi)
		sprite.Direction = degrees
	} else {
		diff_x := context.Sprites[towards.StringValue].X - sprite.X
		diff_y := context.Sprites[towards.StringValue].Y - sprite.Y
		radians := math.Atan2(diff_x, diff_y)
		degrees := radians * (180 / math.Pi)
		sprite.Direction = degrees
	}
}

func Motion_changexby(context *Context, sprite *ScratchSprite, x ScratchValue) {
	moveSpriteWithPenLogging(context, sprite, sprite.X+x.NumberValue, sprite.Y)
}

func Motion_setx(context *Context, sprite *ScratchSprite, x ScratchValue) {
	moveSpriteWithPenLogging(context, sprite, x.NumberValue, sprite.Y)
}

func Motion_changeyby(context *Context, sprite *ScratchSprite, y ScratchValue) {
	moveSpriteWithPenLogging(context, sprite, sprite.X, sprite.Y+y.NumberValue)
}

func Motion_sety(context *Context, sprite *ScratchSprite, y ScratchValue) {
	moveSpriteWithPenLogging(context, sprite, sprite.X, y.NumberValue)
}

func Motion_xposition(sprite *ScratchSprite) ScratchValue {
	return ValueFromFloat64(sprite.X)
}

func Motion_yposition(sprite *ScratchSprite) ScratchValue {
	return ValueFromFloat64(sprite.Y)
}

func Motion_direction(sprite *ScratchSprite) ScratchValue {
	return ValueFromFloat64(sprite.Direction)
}

func Motion_setrotationstyle(sprite *ScratchSprite, style ScratchValue) {}

// Move the sprite to the X and Y coordingates, submitting a new PenOp along the way if needed
func moveSpriteWithPenLogging(context *Context, sprite *ScratchSprite, X, Y float64) {
	oldX, oldY := sprite.X, sprite.Y
	sprite.X, sprite.Y = X, Y
	if !sprite.PenData.Down {
		return
	}
	FromScreenX, FromScreenY := ScratchCoordsToScreenCoords(float32(oldX), float32(oldY))
	from := rl.Vector2{X: FromScreenX, Y: FromScreenY}

	ToScreenX, ToScreenY := ScratchCoordsToScreenCoords(float32(sprite.X), float32(sprite.Y))
	to := rl.Vector2{X: ToScreenX, Y: ToScreenY}

	context.PenOps = append(context.PenOps, PenOp{Opcode: PenOpLine, From: from, To: to, Size: float64(sprite.PenData.Size), Colour: PenDataToRGB(sprite)})

}
