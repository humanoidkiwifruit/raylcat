package ScratchISA

import (
	"math"
	"strconv"
	"strings"
)

func Pen_penDown(sprite *ScratchSprite) {
	sprite.PenData.Down = true
}

func Pen_penUp(sprite *ScratchSprite) {
	sprite.PenData.Down = false
}

// Takes input in HSV 0-255 hash, we need to make it into scratch 0-100 hsv representation
func Pen_setPenColorToColor(sprite *ScratchSprite, colour ScratchValue) {
	hex := strings.TrimPrefix(colour.StringValue, "#")
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	if len(hex) < 6 {
		return
	}

	rv, err := strconv.ParseUint(hex[0:2], 16, 8)
	if err != nil {
		return
	}
	gv, err := strconv.ParseUint(hex[2:4], 16, 8)
	if err != nil {
		return
	}
	bv, err := strconv.ParseUint(hex[4:6], 16, 8)
	if err != nil {
		return
	}

	r := float64(rv) / 255
	g := float64(gv) / 255
	b := float64(bv) / 255
	mx := math.Max(r, math.Max(g, b))
	mn := math.Min(r, math.Min(g, b))
	delta := mx - mn

	sprite.PenData.ColourV = mx * 100
	if mx > 0 {
		sprite.PenData.ColourS = delta / mx * 100
	} else {
		sprite.PenData.ColourS = 0
	}

	h := 0.0
	if delta > 0 {
		switch mx {
		case r:
			h = math.Mod((g-b)/delta, 6)
		case g:
			h = (b-r)/delta + 2
		default:
			h = (r-g)/delta + 4
		}
		h *= 60
		if h < 0 {
			h += 360
		}
	}
	sprite.PenData.ColourH = h / 3.6
}

func Pen_clear(context *Context, sprite *ScratchSprite) {
	context.PenOps = append(context.PenOps, PenOp{Opcode: PenOpClear}) //Submit clear op
}

func Pen_stamp(context *Context, sprite *ScratchSprite) {
	context.PenOps = append(context.PenOps, PenOp{Opcode: PenOpStamp, Sprite: *sprite}) //Submit stamp op
}

func Pen_setPenSizeTo(sprite *ScratchSprite, size ScratchValue) {
	sprite.PenData.Size = int(size.NumberValue)
}

func Pen_setPenColorParamTo(sprite *ScratchSprite, colour_param, value ScratchValue) {
	if colour_param.StringValue == "brightness" {
		sprite.PenData.ColourV = value.NumberValue
	}
	if colour_param.StringValue == "color" {
		sprite.PenData.ColourH = value.NumberValue
	}
	if colour_param.StringValue == "saturation" {
		sprite.PenData.ColourS = value.NumberValue
	}
}

func Pen_changePenColorParamBy(sprite *ScratchSprite, colour_param, value ScratchValue) {
	if colour_param.StringValue == "brightness" {
		sprite.PenData.ColourV += value.NumberValue
	}
	if colour_param.StringValue == "color" {
		sprite.PenData.ColourH += value.NumberValue
	}
	if colour_param.StringValue == "saturation" {
		sprite.PenData.ColourS += value.NumberValue
	}
}
