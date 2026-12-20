package ScratchISA

import (
	"fmt"
	"math"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func Sensing_touchingobject(context *Context, sprite *ScratchSprite, touchingobjectmenu ScratchValue) bool {
	if touchingobjectmenu.StringValue == "_mouse_" {
		response := make(chan bool)
		context.CollisionRequests <- CollisionRequest{Point: &PointCollisionRequest{
			Point:    rl.Vector2{X: float32(Sensing_mousex().NumberValue), Y: float32(Sensing_mousey().NumberValue)},
			Sprite:   sprite,
			Response: response,
		}}
		return <-response
	} else {
		// response := make(chan bool)
		spriteB := context.Sprites[touchingobjectmenu.StringValue]
		if spriteB == nil {
			fmt.Println("failed to lookup sprite: ", touchingobjectmenu.StringValue)
		}
		// request := CollisionRequest{Sprites: &SpritesCollisionRequest{SpriteA: sprite, SpriteB: spriteB, Response: response}}
		// context.CollisionRequests <- request
		// return <-response
		return spritesCollide(sprite,spriteB)

	}
}

func Sensing_distanceto(context *Context, sprite *ScratchSprite, distancetomenu ScratchValue) ScratchValue {
	sx := sprite.X
	sy := sprite.Y
	if distancetomenu.StringValue == "_mouse_" {
		mx := Sensing_mousex().NumberValue
		my := Sensing_mousey().NumberValue
		return ValueFromFloat64(math.Sqrt(math.Pow(mx-sx, 2.0) + math.Pow(my-sy, 2.0)))
	} else {
		ox := context.Sprites[distancetomenu.StringValue].X
		oy := context.Sprites[distancetomenu.StringValue].Y
		return ValueFromFloat64(math.Sqrt(math.Pow(ox-sx, 2.0) + math.Pow(oy-sy, 2.0)))
	}
}

func Sensing_keypressed(key_option ScratchValue) bool {
	return rl.IsKeyDown(key_mappings[key_option.StringValue])
}

func Sensing_mousex() ScratchValue {
	return ValueFromFloat64(float64(rl.GetMouseX() - int32(rl.GetScreenWidth())/2))
}

func Sensing_mousey() ScratchValue {
	return ValueFromFloat64(float64(rl.GetScreenHeight()/2) - float64(rl.GetMouseY()))
}

func Sensing_mousedown() bool {
	return rl.IsMouseButtonDown(rl.MouseLeftButton)
}
func Sensing_resettimer(context *Context) {
	context.Timer = 0.0
	context.LastTimerCheck = time.Now()
}
func Sensing_timer(context *Context) ScratchValue {
	context.Timer += time.Since(context.LastTimerCheck).Seconds()
	context.LastTimerCheck = time.Now()
	return ValueFromFloat64(context.Timer)
}

func Sensing_of(context *Context, object, property ScratchValue) ScratchValue {
	if property.StringValue == "direction" {
		return ValueFromFloat64(context.Sprites[object.StringValue].Direction)
	}
	return ValueFromFloat64(0.0)
}
