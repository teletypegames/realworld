package scene

import (
	inkwell "git.teletypegames.org/engines/inkwell"

	"realworld/inc/content/character"
	"realworld/inc/content/item"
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
		{
			Character: character.Norman,
			At: Point{
				X: 1700,
				Y: 236,
			},
		},
	},
	Hotspots: []Hotspot{
		{
			Name: "norman",
			Label: Text{
				{Lang: "en", Text: "Norman"},
				{Lang: "hu", Text: "Norman"},
			},
			Area: inkwell.Rect(1680, 160, 40, 80),
			OnTalk: character.Norman.Say(Text{
				{Lang: "en", Text: "You found me. I stand two screens to the right."},
				{Lang: "hu", Text: "Megtaláltál. Két képernyővel jobbra állok."},
			}),
		},
		{
			Name: "breakfast_box",
			Label: Text{
				{Lang: "en", Text: "breakfast box"},
				{Lang: "hu", Text: "reggelis doboz"},
			},
			Area: inkwell.Rect(180, 200, 48, 32),
			OnTake: inkwell.If(inkwell.HasItem(item.BreakfastBox),
				character.Paul.Say(Text{
					{Lang: "en", Text: "I already have it."},
					{Lang: "hu", Text: "Már nálam van."},
				}),
				inkwell.Seq(
					inkwell.Give(item.BreakfastBox),
					character.Paul.Say(Text{
						{Lang: "en", Text: "A box at the far left of the world. Mine now."},
						{Lang: "hu", Text: "Egy doboz a világ bal szélén. Most már az enyém."},
					}),
				),
			),
		},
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

var _ = CameraTest.Leads(
	Exit{
		To: Alley,
		Label: Text{
			{Lang: "en", Text: "the alley"},
			{Lang: "hu", Text: "a sikátor"},
		},
		Side: inkwell.ExitRight,
	},
)
