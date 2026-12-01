package scene

import (
	inkwell "git.teletypegames.org/engines/inkwell"

	"realworld/inc/content/character"
)

var CameraTest = SceneManager.Register(&Scene{
	Name: "camera_test",
	Title: Text{
		{Lang: "en", Text: "CAMERA TEST — THREE SCREENS WIDE"},
		{Lang: "hu", Text: "KAMERATESZT — HÁROM KÉPERNYŐ SZÉLES"},
	},
	Layers: []SceneLayer{
		{
			Asset: &Asset{
				Name: "camera_test",
				Path: "assets/bg/camera_test.png",
			},
			Z: -1,
		},
	},
	Walkboxes: []Polygon{
		inkwell.PolyRect(16, 196, 1888, 62),
	},
	Actors: []SceneActor{
		{
			Character: character.Paul,
			At: Point{
				X: 960,
				Y: 232,
			},
		},
	},
	Hotspots: []Hotspot{
		{
			Name: "left_edge",
			Label: Text{
				{Lang: "en", Text: "left edge"},
				{Lang: "hu", Text: "bal szél"},
			},
			Area: inkwell.Rect(16, 60, 120, 100),
			OnLook: character.Paul.Say(Text{
				{Lang: "en", Text: "The left end of the world."},
				{Lang: "hu", Text: "A világ bal vége."},
			}),
		},
		{
			Name: "right_edge",
			Label: Text{
				{Lang: "en", Text: "right edge"},
				{Lang: "hu", Text: "jobb szél"},
			},
			Area: inkwell.Rect(1784, 60, 120, 100),
			OnLook: character.Paul.Say(Text{
				{Lang: "en", Text: "The right end of the world."},
				{Lang: "hu", Text: "A világ jobb vége."},
			}),
		},
		{
			Name: "middle_line",
			Label: Text{
				{Lang: "en", Text: "camera tour"},
				{Lang: "hu", Text: "kameratúra"},
			},
			Area: inkwell.Rect(900, 60, 120, 100),
			OnUse: inkwell.Seq(
				inkwell.CameraPanTo(0, 0),
				inkwell.CameraPanTo(1920, 0),
				inkwell.CameraFollow(),
			),
		},
	},
})
