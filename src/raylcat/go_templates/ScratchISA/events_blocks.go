package ScratchISA

func Event_broadcast(control ScratchScriptControl, broadcast_name ScratchValue) {
	control.BroadcastRequest <- broadcastRequest{name: broadcast_name.StringValue}
}
