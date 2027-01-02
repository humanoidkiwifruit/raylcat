package main

import (
	_ "embed"
	"math/rand" //Present because we need to be able to insert goto-random blocks. Will not be used most of the time
	scratch "scratchgame/ScratchISA"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

//TEMPLATING:CUSTOM_BLOCK_DECLARATIONS

//TEMPLATING:IMAGES
var _ = rand.New //Present in order to silence go's stupid "unused import" compiler error
var _ = time.Now

func main() {
	rl.SetTraceLogLevel(rl.LogNone)
	//rl.SetConfigFlags(rl.FlagVsyncHint)
	//TEMPLATING:INIT_WINDOW
	defer rl.CloseWindow()
	//TEMPLATING:CAP_FRAMERATE

	//TEMPLATING:TEXTURES

	//TEMPLATING:SPRITE_OBJECTS
	//TEMPLATING:INSTANTIATE_CONTEXT

	scratch.LoadPenLayer()
	defer scratch.UnloadPenLayer()

	scratch.SetupGreenFlagScripts(&context)
	update := func() {
		scratch.RunScripts(&context)

		rl.BeginDrawing()
		scratch.DrawStage(context.Stage)
		scratch.DrawPenLayer(&context)
		scratch.DrawSprites(&context)
		//TEMPLATING:DRAW_FRAMERATE
		rl.EndDrawing()
	}
	//TEMPLATING:WASM_SET_MAIN_LOOP
	for !rl.WindowShouldClose() {
		update()
	}
}
