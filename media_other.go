//go:build !windows

package main

import "context"

func audioStatus() audioState                             { return audioState{} }
func playbackStatusContext(context.Context) playbackState { return playbackState{} }
func mediaAction(command) error                           { return errMedia }

func mediaActionContext(context.Context, command) error { return errMedia }
