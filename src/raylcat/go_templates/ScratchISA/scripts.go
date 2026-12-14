package ScratchISA

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type HatBlockOpcode int

const (
	GreenFlag HatBlockOpcode = iota
	KeyPressed
	Clicked
	BroadcastReceived
)

type HatBlock struct {
	Opcode        HatBlockOpcode
	Key           string
	BroadcastName string
}

type broadcastRequest struct {
	name string
}

type ScratchScriptControl struct {
	Cancelled        bool                  // Used in broadcasts, to check if the script is supposed to be cancelled
	Started          bool                  //Used to check whether the script has even had a chance to go. I think we don't want to cancel scripts until they have at least started.
	Hat              HatBlock              // metadata
	RelinquishChan   chan struct{}         //"I would like to relinquish control to the sheduler" (script -> scheduler)
	AwakenChan       chan struct{}         //"Hey script, its your turn to go!" (scheduler -> script)
	DoneChan         chan struct{}         //"This script has reached its end. Please kill me" (script -> scheduler)
	BroadcastRequest chan broadcastRequest //"I would like to broadcast" (script -> scheduler)
	CancelChan       chan struct{}         //"You are being terminated due to your being a broadcast and being superseded" (scheduler -> script)
}

func HandleKeyPressHatBlocks(context *Context) {
	for _, sprite := range context.Sprites {
		for _, script := range sprite.Scripts {
			if script.Hat.Opcode == KeyPressed && rl.IsKeyDown(key_mappings[script.Hat.Key]) {
				spawnSpriteScript(context, sprite, script)
			}
		}
	}
}

func HandleClickedHatBlocks(context *Context) {
	for _, sprite := range context.Sprites {
		for _, script := range sprite.Scripts {
			if script.Hat.Opcode == Clicked {
				if pointHits(context, rl.Vector2{X: float32(Sensing_mousex().NumberValue), Y: float32(Sensing_mousey().NumberValue)}, shadedSprite, sprite) && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
					spawnSpriteScript(context, sprite, script)
				}
			}
		}
	}
	for _, script := range context.Stage.Scripts {
		if script.Hat.Opcode == Clicked {
			if pointHits(context, rl.Vector2{X: float32(Sensing_mousex().NumberValue), Y: float32(Sensing_mousey().NumberValue)}, shadedStage, nil) && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
				spawnStageScript(context, script)
			}
		}
	}

}

func ProcessBroadcastRequest(context *Context, req broadcastRequest) {
	//First we check for any scripts responding to broadcasts that are currently running. We need to kill these to minic scratch behaviour
	for i, control := range context.RunningScriptControls {
		if control.Hat.Opcode == BroadcastReceived && control.Hat.BroadcastName == req.name && control.Started {
			if !control.Cancelled {
				close(control.CancelChan)
			}
			context.RunningScriptControls[i].Cancelled = true //Needs to access the actual item, not a copy so we use indexing
		}
	}

	for _, sprite := range context.Sprites { //Look for broadcast hats in sprites
		for _, script := range sprite.Scripts {
			if script.Hat.Opcode == BroadcastReceived && script.Hat.BroadcastName == req.name {
				spawnSpriteScript(context, sprite, script)
			}
		}
	}

	for _, script := range context.Stage.Scripts { //Look for broadcast hats in stage
		if script.Hat.Opcode == BroadcastReceived && script.Hat.BroadcastName == req.name {
			spawnStageScript(context, script)
		}
	}
}

// Helper to spawn a new script for a sprite
func spawnSpriteScript(context *Context, sprite *ScratchSprite, script SpriteScript) {
	scriptControl := ScratchScriptControl{Hat: script.Hat, AwakenChan: make(chan struct{}), RelinquishChan: make(chan struct{}), DoneChan: make(chan struct{}), BroadcastRequest: make(chan broadcastRequest), CancelChan: make(chan struct{})}
	context.RunningScriptControls = append(context.RunningScriptControls, scriptControl) //Add it to the pool
	go script.Function(sprite, scriptControl, context)                                   //Kick it off
}

// Helper to spawn a new script for the stage
func spawnStageScript(context *Context, script StageScript) {
	scriptControl := ScratchScriptControl{Hat: script.Hat, AwakenChan: make(chan struct{}), RelinquishChan: make(chan struct{}), DoneChan: make(chan struct{}), BroadcastRequest: make(chan broadcastRequest), CancelChan: make(chan struct{})}
	context.RunningScriptControls = append(context.RunningScriptControls, scriptControl) //Add it to the pool
	go script.Function(context.Stage, scriptControl, context)                            //Kick it off
}

func RunScripts(context *Context) {

	HandleKeyPressHatBlocks(context)
	HandleClickedHatBlocks(context)

	indexesThatNeedToBeRemoved := []int{} //List of controls that need to be removed form the pool such that they are not accidentally run next frame

	for i, control := range context.RunningScriptControls {
		if control.Cancelled { //The script is cancelled and should be removed from the pool
			indexesThatNeedToBeRemoved = append(indexesThatNeedToBeRemoved, i)
			continue //Don't do anything else to it
		}
		context.RunningScriptControls[i].Started = true
		control.AwakenChan <- struct{}{}
	ThisRequests: //Responds to any way that the script may wish to interact with the runtime
		for {
			select {
			case <-control.RelinquishChan: //Script is finished for now, yielding to the scheduler
				break ThisRequests
			case req := <-context.CollisionRequests: //Script needs to perform collision detection
				ProcessCollisionRequest(context, req)
			case req := <-control.BroadcastRequest: //Script needs to perform a broadcast
				ProcessBroadcastRequest(context, req)
			case <-control.DoneChan: //The script has finished its last block
				indexesThatNeedToBeRemoved = append(indexesThatNeedToBeRemoved, i)
				break ThisRequests
			}
		}
	}
	for _, controlindex := range slices.Backward(indexesThatNeedToBeRemoved) {
		context.RunningScriptControls = slices.Delete(context.RunningScriptControls, controlindex, controlindex+1) //Remove all trimmed script controls
	}
}

func SetupGreenFlagScripts(context *Context) {
	for _, sprite := range context.Sprites {
		for _, script := range sprite.Scripts {
			if script.Hat.Opcode == GreenFlag { //Check all the sprites for green flag scripts
				spawnSpriteScript(context, sprite, script)
			}
		}
	}
	for _, script := range context.Stage.Scripts {
		if script.Hat.Opcode == GreenFlag { //Check the stage for green flag scripts
			spawnStageScript(context, script)
		}
	}
}
