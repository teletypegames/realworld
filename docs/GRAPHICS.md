# Wide scenes, animation and layers

How Underwater Sun Rising draws a scene wider than the screen, how a picture
moves, and how Paul can be built from several layers. Each part explains how
it works, then walks through doing it. It needs inkwell v0.11.0 or later. The numbers in it (320×150 art, 2×,
960 at most) are this game's settings. inkwell has none built in.

All art is made the one allowed way. Each picture is an indexed `.aseprite`
file under `assets_src/`, drawn in LibreSprite or the Toolbox's WarpEngine
Paint. Paint exports it into `assets/`, and `we.paint.json` records each
source → export pair. A PNG in `assets/` is never edited by hand.

```bash
warpengine-paint export          # export every source in we.paint.json
warpengine-paint check           # fail if an export is not what Paint writes
```

`warpengine-paint` is the Toolbox's command-line Paint. Each Toolbox release
has it as `warpengine-paint.cjs`; run it with `node`.

---

## 1. Wide scenes

### How it works

**The frame.** The game screen is 640×380. The scene is drawn in the strip
between the top bar and the HUD: `SceneRect` is 640×242 at y = 20.

**The art.** A background is pixel art **150 pixels tall**. The game sets
`SceneFit: inkwell.FitCover`, so the art is scaled by the same factor on both
axes until it covers the strip. With `SceneView: 320`, a 320-wide part of the
picture fills the 640-wide screen, so the scale is **2×**.

**What gets cut off.** 150 rows at 2× is 300 screen pixels, but the strip is
only 242 tall. The 29 screen pixels above and below are cut, which is about
**14.5 rows of the art at the top and at the bottom**. Keep anything that
matters, such as a sign, a face or a number, between **rows 15 and 135**.

**The width.** These limits are Underwater Sun Rising's, set in the `Game`
literal in `main.go`, not inkwell's: `SceneView: 320` is the art width one
screen shows, and `MaxSceneWidth: 960` is the widest background `Validate`
lets through. inkwell takes any resolution and any ratio. Another game sets
its own numbers, or no `MaxSceneWidth` at all for no limit. In this game a
background can be:

| Width of the art | What happens |
|---|---|
| 320 | One screen. The camera never moves. |
| 321–960 | The scene scrolls. 960 is three screens, the maximum. |
| narrower than 320 | Centred, with the theme's backdrop beside it. |
| wider than 960 | Above `MaxSceneWidth`: `Validate` fails with `ErrBadPicture` and the game does not start. |

**World coordinates.** Every position in a scene file is measured in screen
pixels across the *whole* picture at 2×: actor positions, `Start`, hotspot
areas, walkboxes and props. So a 960-wide background is a world
**1920 wide**: x = 0 is its left edge, x = 960 its middle, x = 1920 its right
edge. y is the same as in a one-screen scene. Positions do not change as the
camera moves. The engine converts the mouse to world coordinates before it
looks for a hotspot.

**The camera.** `CameraX` is how far the view has moved right, in world
pixels, from 0 up to `world width − 640`.
- **Entering a scene**, the camera stands at the middle of the picture.
- **The dead zone.** While Paul stays within the middle third of the screen,
  the camera does not move. When he walks out of it, the camera slides after
  him with smooth, frame-rate-independent easing, and stops at the edges of
  the picture.
- **What does not move.** The HUD and the top bar stay put. Exits sit at the
  edges of the *world*, not of the screen, so the right exit of a 960-wide
  scene is at x = 1920.

**Taking the camera over from a script.** Four actions, usable anywhere an
action goes (`OnUse`, a trigger, a `Seq`):

| Action | What it does |
|---|---|
| `inkwell.CameraScroll(speed)` | Moves the camera at `speed` world px/s; negative goes left. It runs until the edge or the next camera action. `0` holds. |
| `inkwell.CameraHold()` | Stops the camera where it is. Paul is no longer followed. |
| `inkwell.CameraPanTo(x, speed)` | Slides until world point `x` is in the middle of the screen, then holds. The action **waits** until it arrives, so the next step of a `Seq` comes after. A speed of `0` uses the default, 240 px/s. |
| `inkwell.CameraFollow()` | Gives the camera back to Paul. |

Entering a scene always gives the camera back to Paul, so a script that
forgets `CameraFollow` cannot leave the next scene stuck.

### Tutorial: a scene three screens wide

The worked example is `camera_test`
(`inc/content/scene/scene.cameratest.go`). Run it with:

```bash
go run . -scene camera_test
```

**1. Draw the background** at **960×150**. Draw it in LibreSprite or Paint,
or start it from a PNG:

```bash
warpengine-paint new assets_src/bg/street_long.aseprite --preset free \
  --palette image --png street_long.png \
  --set warpengine.export.path=assets/bg/street_long.png
warpengine-paint export assets_src/bg/street_long.aseprite
```

`--palette image` takes the PNG's own colours, so the PNG may have at most
255 of them. `--set warpengine.export.path=…` writes the pair into
`we.paint.json`.

**2. Write the scene.** The background is the layer at `Z: -1`. The game's
default floor (`scene.Floor`) is only one screen wide, so a wide scene needs a
floor of its own, as wide as the world:

```go
var StreetLong = SceneManager.Register(&Scene{
	Name: "street_long",
	Title: Text{
		{Lang: "en", Text: "MARKET STREET"},
		{Lang: "hu", Text: "MARKET STREET"},
	},
	Layers: []SceneLayer{
		{
			Asset: &Asset{
				Name: "street_long",
				Path: "assets/bg/street_long.png",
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
})
```

**3. Place things in world coordinates.** A hotspot over the third screen of
the art lies between x = 1280 and x = 1920. To place something in the art,
take its pixel position in the `.aseprite` and double it: art (700, 60) is
world (1400, 120).

**4. A camera move in a cutscene.** This slides over to show the bus stop at
the far end, waits there, then gives the camera back:

```go
OnEnter: inkwell.Seq(
	inkwell.CameraPanTo(1760, 300),
	character.Paul.Say(Text{
		{Lang: "en", Text: "There's the bus stop."},
		{Lang: "hu", Text: "Ott a buszmegálló."},
	}),
	inkwell.CameraFollow(),
),
```

**5. Check it.** `go build ./...`, then run the scene. A background over 960
wide, or a broken pair in `we.paint.json` (`warpengine-paint check`), stops it
before it starts.

---

## 2. Animation

### How it works

**Where a picture can move.** Every picture slot except a scene's background
takes an `inkwell.Picture`:
- a character's poses (`Poses`, one per `PoseIdle` / `PoseWalk` /
  `PoseTalk` / `PoseWait`);
- an item's `Sprite` (in the inventory and on the cursor);
- a scene layer above the background;
- a `Prop`, a picture placed at a point of a scene.

**The two Picture types.**
- `inkwell.Sprite`: a sheet and frames cut out by hand. With no frames, the
  whole sheet is one still picture.
- `inkwell.SpriteAnimation`: a **strip**, with the phases drawn side by side
  at equal width in one row. This is what LibreSprite's sheet export and
  Paint's export write. Paint's default is one row (`columns` 0).

**The timing of a SpriteAnimation.** There are two ways to say it:

1. **In code:** `Frames` is how many phases the strip holds, and `FPS` how
   many show each second. Each phase is the strip's width ÷ `Frames` wide.
2. **From the JSON:** Paint and LibreSprite write an Aseprite JSON beside the
   strip, with every frame's rectangle, its own duration in milliseconds, and
   the tags. Name that file as `Data`, and the frames and timing come from
   it; `Frames` and `FPS` are then ignored. `Tag` plays one tag's frames in
   the tag's direction (forward, reverse, pingpong), so **one sheet can hold
   every pose**.

**`Mode`** says how the frames play:
- `PlayLoop` (the default) starts over after the last frame;
- `PlayOnce` plays once and holds the last frame;
- `PlayPingPong` plays forward, then back.

A tag in the JSON brings its own direction.

**Which clock.**
- A **character pose** starts from its first frame whenever the pose changes,
  so a `PlayOnce` pose plays once and holds.
- **Items** run on the game clock.
- **Scene layers and props** run from the moment the scene is entered, so a
  `PlayOnce` prop plays again on every visit.

**Size and facing.** A character's frame is drawn stretched into its box: the
character's `W`×`H`, its feet at its position. **Draw the frames in the
proportions of that box**, or they get squashed. `Faces` says which way the
artwork looks. When the character walks the other way, the frame is drawn
mirrored, so one walk cycle serves both directions.

**What `Validate` refuses.** All of these come wrapped in
`inkwell.ErrBadPicture`, and the game does not start:
- a `Tag` the JSON does not have;
- a JSON that does not parse;
- a strip whose width `Frames` does not divide;
- an animated background (the lowest layer must be a still `Asset`).

A file that is *missing* is not an error: it draws as a placeholder.

### Tutorial: Paul's walk cycle

**1. Draw it.** Make one `.aseprite` for Paul with every pose in it, and
mark the poses as tags: `idle` (4 frames), `walk` (8 frames), `talk` (2
frames). Give each frame its duration in Paint's frame bar. Make the canvas
the proportions of Paul's box (`W: 28, H: 68`), for example 28×68 or 56×136.

**2. Export it.**

```bash
warpengine-paint export assets_src/sprite/paul.aseprite
```

The result is `assets/sprite/paul.png`, all frames in one row, and
`assets/sprite/paul.json` beside it.

**3. Name the poses.** All poses share one sheet and one JSON; each takes its
tag:

```go
var paulSheet = &inkwell.Asset{
	Name: "paul-sprite",
	Path: "assets/sprite/paul.png",
}

var paulData = &inkwell.Asset{
	Name: "paul-data",
	Path: "assets/sprite/paul.json",
}

var Paul = CharacterManager.Register(&Character{
	Name: "paul",
	W:    28,
	H:    68,
	Poses: map[inkwell.Pose]inkwell.Picture{
		inkwell.PoseIdle: &inkwell.SpriteAnimation{
			Sheet: paulSheet,
			Data:  paulData,
			Tag:   "idle",
			Faces: inkwell.FacingRight,
		},
		inkwell.PoseWalk: &inkwell.SpriteAnimation{
			Sheet: paulSheet,
			Data:  paulData,
			Tag:   "walk",
			Faces: inkwell.FacingRight,
		},
		inkwell.PoseTalk: &inkwell.SpriteAnimation{
			Sheet: paulSheet,
			Data:  paulData,
			Tag:   "talk",
			Faces: inkwell.FacingRight,
		},
	},
})
```

**Without the JSON.** Give the count and the speed instead of `Data`/`Tag`.
Each pose is then its own strip:

```go
inkwell.PoseWalk: &inkwell.SpriteAnimation{
	Sheet: &inkwell.Asset{
		Name: "paul-walk",
		Path: "assets/sprite/paul_walk.png",
	},
	Frames: 8,
	FPS:    12,
},
```

**4. Other slots** take the same type. An item that glints, or a neon sign
that flickers in a scene:

```go
Props: []inkwell.Prop{
	{
		Name: "neon",
		Picture: &inkwell.SpriteAnimation{
			Sheet: &inkwell.Asset{
				Name: "neon",
				Path: "assets/prop/neon.png",
			},
			Frames: 2,
			FPS:    2,
		},
		At: Point{
			X: 512,
			Y: 120,
		},
		Z: -1,
	},
},
```

**Sizing a prop.** A prop with no `W`/`H` is drawn at its frame's size times
the scene's scale (2×), so art drawn at the background's scale fits as is.
`Z: 0` sorts the prop with the characters by its feet; a negative `Z` draws it
behind everyone, a positive one in front.

---

## 3. Paul in layers

### How it works

**What a layer is.** A `Sprite` or a `SpriteAnimation` can be several sheets
on top of each other. `Layers` lists further PNGs drawn over `Sheet` in order:
the sheet first, then the layers one after the other. Every layer:

- is **the same size as the sheet**;
- is **cut into the same frames** as the sheet: by `Frames` for a strip, or by
  the sheet's JSON rectangles when `Data` is set. A layer needs no JSON of its
  own;
- plays **on the same clock**, so frame 3 of the body and frame 3 of the coat
  always show together;
- is **mirrored and scaled together** with the sheet.

**What it is for.** Paul's body, his coat and his eyes can be drawn as
separate files. Each part can then be redrawn on its own, and a part can be
exchanged (another coat) without touching the rest. For a still sprite, it is
simply several PNGs stacked.

**Faults.**
- A layer file that is **missing** is left out; the rest still draws.
- A layer of **another size** than the sheet is a `Validate` error
  (`sprite.ErrLayerSize` inside `ErrBadPicture`). If one slips through at run
  time, it is left out and logged once.

**Timing.** The layers share the sheet's timing, so every layer needs the
same number of phases. Something that should blink on its own rhythm is drawn
into the phases of its layer. A layer whose frame does not change shows the
same picture in every phase, like eyes that stay open.

### Tutorial: body, coat and eyes

**1. Split the drawing into files.** Make one `.aseprite` per layer, all with
**the same canvas size, the same number of frames and the same tags** as
Paul's main file:

```
assets_src/sprite/paul_body.aseprite   the body: head, hands, legs
assets_src/sprite/paul_coat.aseprite   the coat over it, see-through elsewhere
assets_src/sprite/paul_eyes.aseprite   the eyes on top, see-through elsewhere
```

The easiest way is to make the body first, then copy the file and erase what
does not belong to the coat (or the eyes), keeping the frames and tags.
Everything not drawn on an upper layer stays transparent, so the layer below
shows through.

**2. Register and export them.** Each file becomes its own pair in
`we.paint.json`:

```json
"assets_src/sprite/paul_body.aseprite": { "path": "assets/sprite/paul_body.png" },
"assets_src/sprite/paul_coat.aseprite": { "path": "assets/sprite/paul_coat.png" },
"assets_src/sprite/paul_eyes.aseprite": { "path": "assets/sprite/paul_eyes.png" }
```

```bash
warpengine-paint export
warpengine-paint check
```

Three strips come out, all the same size, each with its own JSON. Only the
body's JSON is used: it cuts the coat and the eyes too.

**3. Put them together.** The body is the `Sheet` with its `Data`. The coat
and the eyes are `Layers`, in drawing order:

```go
var paulBody = &inkwell.Asset{
	Name: "paul-body",
	Path: "assets/sprite/paul_body.png",
}

var paulData = &inkwell.Asset{
	Name: "paul-data",
	Path: "assets/sprite/paul_body.json",
}

var paulLayers = []*inkwell.Asset{
	{
		Name: "paul-coat",
		Path: "assets/sprite/paul_coat.png",
	},
	{
		Name: "paul-eyes",
		Path: "assets/sprite/paul_eyes.png",
	},
}

var Paul = CharacterManager.Register(&Character{
	Name: "paul",
	W:    28,
	H:    68,
	Poses: map[inkwell.Pose]inkwell.Picture{
		inkwell.PoseIdle: &inkwell.SpriteAnimation{
			Sheet:  paulBody,
			Data:   paulData,
			Tag:    "idle",
			Layers: paulLayers,
			Faces:  inkwell.FacingRight,
		},
		inkwell.PoseWalk: &inkwell.SpriteAnimation{
			Sheet:  paulBody,
			Data:   paulData,
			Tag:    "walk",
			Layers: paulLayers,
			Faces:  inkwell.FacingRight,
		},
	},
})
```

**4. A still in layers** works the same way on a `Sprite`. For example, a
tape with its label as a separate PNG:

```go
Sprite: &inkwell.Sprite{
	Sheet: &inkwell.Asset{
		Name: "tape",
		Path: "assets/item/tape.png",
	},
	Layers: []*inkwell.Asset{
		{
			Name: "tape-label",
			Path: "assets/item/tape_label.png",
		},
	},
},
```

**5. Check it.**
- `go build ./...`, then run the game (`go run . -scene alley`) and walk Paul
  both ways. The coat and the eyes must stay on the body in every frame and
  mirror with it.
- If the coat is missing, look at the log: a layer of another size is left out
  with a line naming it.
- If the game does not start, `Validate` names the pose and the layer whose
  size differs.
