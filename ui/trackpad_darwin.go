//go:build !ios

package ui

func init() { trackpadOnDemand = newTrackpad }
