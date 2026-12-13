package ScratchISA

import (
	"strconv"
	"strings"
)

func Pen_penDown(sprite *ScratchSprite) {
	sprite.PenData.Down = true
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

func Pen_clear(sprite *ScratchSprite) {}

func Pen_stamp(sprite *ScratchSprite) {}
