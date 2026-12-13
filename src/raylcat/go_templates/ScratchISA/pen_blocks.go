package ScratchISA

import (
	"strconv"
	"strings"
)

func Pen_penDown(sprite *ScratchSprite) {
	sprite.PenData.Down = true
}

func Pen_penUp(sprite *ScratchSprite) {
	sprite.PenData.Down = false
}

func Pen_setPenColorToColor(sprite *ScratchSprite, colour ScratchValue) {
	cleaned := strings.TrimPrefix(colour.StringValue, "#")
	runes := []rune(cleaned)
	h, err := strconv.Atoi(string(runes[0:2]))
	if err == nil {
		sprite.PenData.ColourH = h
	}

	s, err := strconv.Atoi(string(runes[2:4]))
	if err == nil {
		sprite.PenData.ColourS = s
	}

	v, err := strconv.Atoi(string(runes[4:6]))
	if err == nil {
		sprite.PenData.ColourV = v
	}
}

func Pen_clear(sprite *ScratchSprite) {
	sprite.PenData.WantsToClear = true
}

func Pen_stamp(sprite *ScratchSprite) {
	sprite.PenData.WantsToStamp = true
}

func Pen_setPenSizeTo(sprite *ScratchSprite, size ScratchValue) {
	sprite.PenData.Size = int(size.NumberValue)
}

func Pen_setPenColorParamTo(sprite *ScratchSprite, colour_param, value ScratchValue) {
	if colour_param.StringValue == "brightness" {
		sprite.PenData.ColourV = int(value.NumberValue)
	}
	if colour_param.StringValue == "color" {
		sprite.PenData.ColourH = int(value.NumberValue)
	}
}

func Pen_changePenColorParamBy(sprite *ScratchSprite, colour_param, value ScratchValue) {
	if colour_param.StringValue == "brightness" {
		sprite.PenData.ColourV += int(value.NumberValue)
	}
	if colour_param.StringValue == "color" {
		sprite.PenData.ColourH += int(value.NumberValue)
	}
}
