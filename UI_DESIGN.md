# Hollow Ward: UI design (U0)

The plan for rebuilding the presentation layer on branch `ui`. It follows `UI_BUILD_PROMPT.md`; where the two disagree, the prompt wins. Nothing here changes a rule: `internal/sim` gains read-only queries, `internal/content` is untouched, and `make balance` must keep printing what it prints on `main`.

Status: built, U1 to U6. This file is the plan as it stood at U0. Where the build differs, `DECISIONS.md` D84 to D119 say how, and `PROGRESS.md` says what is done and what a first playtest should look for.

## 1. What the spikes proved

`game/spike.go` is a small scene with a script that checks itself. `make spikes` runs it headless. `make spikes-window` runs it in a real window on a virtual display at 1280×720 and 1920×1080, and also reads a drawn pixel back. Both exit 0 only if every check passes.

| Needed | How it was proven | Result |
| --- | --- | --- |
| Custom drawing | A Go-defined `Control` overrides `Draw` and draws a polygon, a thick line, an arc and a string. The window run reads the pixel inside the polygon and compares it with the polygon's colour. | Works at both sizes. |
| A tween | One `Tween` moves a property (`position:x`) and calls a Go function (`MethodTweener`) in parallel for 300 ms. The script sees the value part-way and at its end. A second tween is ended at once with `CustomStep`. | 282 to 299 ms; the stepped tween is finished in the same frame. |
| Drag and drop | Go-defined controls implement `GetDragData`, `CanDropData` and `DropData`. The script drags with synthetic mouse events only. | The drop target receives `"steward:1"`. |
| A synthetic mouse click | `Input.ParseInputEvent` with a button-down and a button-up at the centre of a `Button`. A second click on empty space must press nothing. | The button is pressed once; the miss presses nothing. |

Four facts about graphics.gd and Godot 4.7.2 that the build will rely on:

- **Input events are in window coordinates.** Once the window is not 1280×720 the canvas is stretched, so a canvas point must go through the viewport's final transform before it is sent. The spike does this and passes at 1920×1080.
- **A drag starts from distance moved, read from each motion event's `relative`.** Motion events with positions alone never start one. The mouse smoke test must set `relative`.
- **The engine's own hit test is available.** After a motion event, `Viewport.GuiGetHoveredControl` names the control under the mouse, or `Control.Nil` over empty space. That is how the mouse smoke test will tell "landed on nothing" from "landed on the wrong control".
- **Everything works under `--headless`** except reading pixels: hit-testing, drag and drop and tweens all run without a renderer. So `make smoke-mouse` can run headless on CI.

No blocker. Nothing needs GDScript.

## 2. The shell

Every in-tenure screen is drawn inside one shell. Sizes are in canvas units; at 1280×720 a unit is a pixel.

| Region | Size at 1280×720 | Holds |
| --- | --- | --- |
| Top bar | 1280 × 56 | Loop ribbon, tenure track, the Dreamer meter, stores, Ledger button |
| Stage | 960 × 600 | The village, the hollow, the fight, the report |
| Inspector | 320 × 600, right | The full explanation of whatever was clicked; scrolls |
| Action bar | 1280 × 64 | Decrees and the Workshop by day; the primary action, bottom right, always |

The shell is built from containers with anchors and size flags. The inspector has a minimum width of 320 and takes 25% of the width above that. The stage takes the rest. The city map is drawn in its own 960×600 space and scaled to fit the stage, keeping its shape. `project.godot` gets `window/stretch/aspect="expand"` beside the existing `canvas_items`.

One consequence of `canvas_items` worth knowing: 1280×720, 1600×900 and 1920×1080 are all 16:9, so all three show the same 1280×720 layout, scaled by 1, 1.25 and 1.5. The containers only reflow at other shapes. So `make shots` will also take 1440×900 (16:10), which gives a 1280×800 canvas and actually exercises the flex.

Title, letter, Ledger and summary are full-screen pages without the shell: there is no tenure to show a loop for, or the tenure is over.

### Tokens (`game/tokens.go`)

- Spacing: 4, 8, 12, 16, 24.
- Type scale: 12, 14, 16, 20, 28, 48.
- Surfaces and text keep today's dark palette: back `#121016`, panel `#1e1b26`, panel-high `#2a2635`, line `#3a3548`, text `#d8d2c4`, dim `#8c867a`, accent gold `#c9a227`.
- State colours: good `#5a9666`, warn `#c77b2b`, danger `#9c242e`.
- Need colours, each shared by its enemy family and material everywhere:

| Need | Family | Material | Colour | Icon shape |
| --- | --- | --- | --- | --- |
| Supply | Hunger | hungerbone | bone `#cfbd9f` | a bowl; the family is a jaw; the material is a bone |
| Order | Riot | ash-masks | ash blue `#7f9fc4` | a shield; the family is a torch; the material is a mask |
| Upkeep | Rot | blackcap | verdigris `#45a5a0` | a hammer; the family is a spore; the material is a mushroom |

- The Dreamer: violet `#7a5cb8`, used for nothing else.

Today's Rot green (`#6f8f4a`) sits too close to the "good" green, so Upkeep moves to verdigris. The colour-blind pass in U6 checks these in a simulator; the shapes carry the meaning either way.

### Icons (`game/icons.go`)

One file of glyphs, each a function that returns `Polygon2D` and `Line2D` nodes in a 16 or 24 unit box, in one colour, readable as a silhouette. The set: three needs, three resources (coin, grain, timber), three materials, seven jobs, five room kinds (entry, fight, hazard, safe room, heart), four enemy intents (strike, guard, buff, special), steward, Downed, dead, Scar, exhausted, ward, and the six district marks that exist today.

The four intent classes are a presentation grouping of the sim's 17 moves, kept in `game/model` with a test that every move has a class:

| Class | Moves |
| --- | --- |
| Strike | Strike, Lunge, Maul, Gorge, Engulf |
| Guard | Gather |
| Buff | Rally, Devour |
| Special | Gnaw, Shove, Brand, Surge, Spore, Wither, Break Ranks, Collapse, Spores |

### Widgets (`game/widgets.go`)

- **Cause chip.** The need's or building's icon and colour, and the cause's own words: "Market Supply was 18". Hover: one line. Click: the city view selects that district and highlights the need or building (action id `chip:<cause id>`). Used wherever a `sim.Cause` appears.
- **Meter.** A bar with optional tick marks, a limit mark and a ghost segment. Its value tweens.
- **Citizen card.** Job glyph, name, home, HP, Attack, Guard, Speed, ability, traits, scars, status icons.
- **Action button.** Carries an action id, a label, cost icons and a shortcut. When the rules refuse its command it looks disabled but still takes the click, and answers with the toast.
- **Toast.** The rule's own reason, shown beside the control that was refused, gone after 2.5 s.
- **Hint.** A callout with a pointer, attached to one element per screen, first tenure only, with a dismiss button.

Hover shows a short tooltip. Click opens the full explanation in the inspector. Nothing is reachable by hover alone.

### Motion (`game/tween.go`)

One helper makes every tween: 300 ms at most, never blocking input. Under `--autoplay`, `--autoplay-mouse` and `--headless` the helper ends each tween at once with `CustomStep`, as the spike does.

### Fonts

Default: bundle one OFL display face, IM Fell English, for headings and the Dreamer's voice, and keep the engine's built-in Open Sans for everything else. Recorded in `DECISIONS.md` when it lands in U1.

## 3. Wireframes at 1280×720

One character is 10 units wide and one line is 20 tall, so each screen is 128 columns by 36 lines. Numbers and names are examples; the real ones come from the sim and from `content`. `[Supply 31]` is a cause chip. `c6`, `g30` and `t20` are costs with the coin, grain and timber icons.

### 3.1 City view (day)

```
================================================================================================================================
 [DAY] > dusk > night > dawn            THE DREAMER  37.5 / 100    tonight +19.6      coin 24   grain 31   timber 12  [Ledger 2]
 o o M o D# o @ . . . . . . . . . . . . [##########################++++............:] bone 3    masks 0    cap 1
================================================================================================================================
~~~~~~~~ ###################################################################################### +- THE MARKET -----------------+
~~~~~~~~ #+- MILLS  N 28 -------+~~ +- TEMPLE  N 23 ----+   +- TENEMENTS  N 32 --------------+# | Grain Factor Thrace          |
~~~~~~~~ #|S== O=== U==         |~~ |S=== O=== U==      |   |S== O== U===                    |# | NEGLECT 46        turns at 40|
~~~~~~~~ #|[^][^][^]  &reeve    |~~ |[*][^]    &prior   |   |[^][^]   &rentmaster            |# | #########  23.0 [Supply 31]  |
~~~~~~~~ #|wheel store bake     |~~ |sanct alms         |   |well stair                      |# | ####       10.0 [Granary 22] |
~~~~~~~~ #|o o o o   +9 grain   |~~ |o o o     +3 coin  |   |o o x     +2 coin   (x dead)    |# | ###         7.3 [Upkeep 78]  |
~~~~~~~~ #|(Odo) +30 Supply     |~~ |                   |   |                                |# | ##          5.7 [Order 83]   |
~~~~~~~~ #|      +15 Bakehouse  |~~ |                   |   |                                |# | NEEDS         per day  breeds|
~~~~~~~~ #|                     |~~ |                   |   +--------------------------------+# | S ===....  31   -15    Hunger|
~~~~~~~~ #+---------------------+~~ +-------------------+                                     # | O =======  83   -12          |
~~~~~~~~ #~~~~~~~~~~~~~~~~~~~~~~~~~                                                           # | U ======.  78   -11          |
~~~~~~~~ #+- DOCKS  TURNED n5 --+                    +- MARKET  N 46 ! -+  +- WATCH  N 32 ---+# | BUILDINGS      cond  becomes |
~~~~~~~~ #|/ / / hollow / / / / |                    |>> TURNS TONIGHT  |  |S== O== U===     |# | [!] Granary     22   hazard  |
~~~~~~~~ #|[.][.][.]  dark,     |     +- LID ---+    |S= O=== U==       |  |[^][*]  &captain |# |     The Empty Granary  [Ward]|
~~~~~~~~ #|/ / / /    cracked   |     | .-""-.  |    |[!][^][^]  &factor|  |barr gate        |# | [^] Counting H. 67   -       |
~~~~~~~~ #|makes nothing,       |     |( crack )|    |gran count stalls |  |o o o   +1 coin  |# | [^] Stalls      58   -       |
~piers>~ #|+15 Dreamer each dusk|     | '-..-'  |    |o o z    +4 coin  |  |                 |G | IF IT TURNED TONIGHT         |
~~~~~~~~ #|/ / / / / / / / / / /|     |  37.5   |    |(Ilse) +30 Supply |  |                 |# |  Gaunts x3      [Supply 31]  |
~~~~~~~~ #|                     |     +---------+    |       +15 Granary|  |                 |# |  not in Ledger  [Granary 22] |
~~~~~~~~ #|                     |                    |                  |  |                 |# |  at the heart ? [grievance]  |
~~~~~~~~ #+---------------------+                    +------------------+  +-----------------+# | RESIDENTS     job  work  HP  |
~~~~~~~~ ###################################################################################### |  Anselm  merchant 100%  14   |
 Lens: [Neglect] Supply Order Upkeep Output People                                              |  Berta   merchant 100%  13   |
+- Stewards -----------+ +- Event: Rats  -------> the Mills ----------+ +- Tonight ------------+|  Corin z smith     50%  18   |
|(Brann) idle: drag or | | Rats in the walls of the Mills. More than  | |The Market turns: N 46|| STEWARD Ilse  posted here    |
|click, then a district| | last year. They are not afraid.            | |[Supply 31] [Gran. 22]||  need [lowest] S O U [Recall]|
|keys 1 2 3            | | [Pay the ratcatchers c6] [Let them be free]| |Dreamer +4.6 and +15.0||  bldg [worst] Gr Co St       |
+----------------------+ +--------------------------------------------+ +----------------------++------------------------------+
================================================================================================================================
 DECREE (one a day):  [Ration Grain g30] [Curfew c36] [Corvee t20]                    Tonight: the Market turns, Dreamer +19.6.
 [Shore Up: Market c8 t12] [Relief: Market c16 g16]      [Workshop 1]                                      [ END THE DAY  (E) ]
================================================================================================================================
```

- **Top bar.** Loop ribbon with the current step lit. Tenure track: 20 pips; `o` quiet, a district's mark where one turned (`M`, `D`), `#` beside it if it was left open, `@` the current night. The Dreamer meter has ticks every 10, the limit at 100 and, by day, the ghost segment from the forecast.
- **Stage.** The village (section 4). Lens switcher under the wall. Steward tray, today's event and the "Tonight" panel sit below the wall so they never cover a district. The event card draws a line to the district it concerns.
- **Inspector.** The selected district in short sections. Clicking a building, a resident, the key figure or the Lid opens that instead.
- **Action bar.** Decrees, one a day; a targeted decree names the selected district on its button. Workshop, with a badge for what can be made now. The forecast again, and "End the day".
- **Glance test.** Without hovering: the "turns tonight" banner and the Tonight panel say which district turns and why; the ghost segment and the action bar say how far the Dreamer rises; each posted steward's label says what it will do; each building shows ruined, worn or kept; each resident shows working, exhausted or dead; each district shows what it makes today.

### 3.2 Workshop drawer

```
                                    +- WORKSHOP (drawer over the stage, Esc closes) -----------+
                                    | From what the hollows drop. Each chain reads left to     |
                                    | right: starve a need, meet its family, take its material.|
                                    |                                                          |
                                    | (S) Starve Supply > (H) Hunger > hungerbone  you hold 3  |
                                    |     > Bone Charms    4 bone   +HP for all     [Make it]  |
                                    |     > Granary Seals  3 bone   Supply -3/day   [Make it]  |
                                    | (O) Starve Order  > (R) Riot   > ash-masks   you hold 0  |
                                    |     > Ash Hoods      4 masks  +Guard for all  needs 4    |
                                    |     > Curfew Bells   3 masks  Order -3/day    needs 3    |
                                    | (U) Starve Upkeep > (T) Rot    > blackcap    you hold 1  |
                                    |     > Black Mortar   3 cap    Upkeep -3/day   needs 2    |
                                    |     > Blackcap Ward  1 cap    one building decays        |
                                    |       half as fast: buy it on a building in the          |
                                    |       inspector.                                         |
                                    | (S)+(O) Hunger and Riot > hungerbone + ash-masks         |
                                    |     > Bone-and-Ash Blades  3 bone 3 masks  +Attack       |
                                    |                                                          |
                                    | Made: none yet.          Upgrades last this tenure.      |
                                    |                                                          |
                                    |                                                          |
                                    +----------------------------------------------------------+
```

The drawer slides over the stage from the right. Each line is drawn as a chain of icons with arrows: the need to starve, the family it breeds, the material that family drops, the upgrade. This is pillar 3 on screen. Wards are bought on a building in the inspector, as now.

### 3.3 Dusk

```
================================================================================================================================
 day > [DUSK] > night > dawn            THE DREAMER  57.1 / 100     tonight +19.6     coin 24   grain 31   timber 12  [Ledger 2]
 o o M o D# o M@ . . . . . . . . . . . .[##########################++++............:] bone 3    masks 0    cap 1
================================================================================================================================
~~~~~~ ######################################################################                   +- TONIGHT --------------------+
~~~~~~ #+- Mills --------+  +- Temple ------+   +- Tenements --------------+# THE DREAMER RISES | THE MARKET HAS TURNED        |
~~~~~~ #|                |  |               |   |                          |# +4.6  the Market  | Neglect 46. Why:             |
~~~~~~ #|                |  |               |   |                          |#       turned      |  [Supply 31] [Granary 22]    |
~~~~~~ #|                |  |               |   |                          |# +15.0 the Docks   |  [Upkeep 78] [Order 83]      |
~~~~~~ #|                |  |               |   |                          |#       still turned|                              |
~~~~~~ #+----------------+  +---------------+   +--------------------------+# 37.5  ->  57.1    | OPEN HOLLOWS (pick one)      |
~~~~~~ #              "IT IS WARM UNDER THE GRANARY."                       #                   | > The Market   new   8 rooms |
~~~~~~ #+- DOCKS n5 -----+     +- LID ---+  +- MARKET -----+  +- Watch ----+#                   |   The Docks    2 nights  9   |
~~~~~~ #|/ / / / / / / / |     |         |  |/ turning / / |  |            |#                   |                              |
~~~~~~ #|[click: choose] |     |         |  |<< CHOSEN >>  |  |            |#                   | THE MARKET: THE LEDGER SAYS  |
~~~~~~ #|                |     |         |  |              |  |            |#                   |  Gaunts x3     [Supply 31]   |
~~~~~~ #|                |     |         |  |              |  |            |#                   |  Something not in the Ledger |
~~~~~~ #|                |     +---------+  |              |  |            |#                   |    x2          [Supply 31]   |
~~~~~~ #+----------------+                  +--------------+  +------------+#                   |  A hazard not in the Ledger  |
~~~~~~ ######################################################################                   |                [Granary 22]  |
PARTY  [1 Corin smith] [2 Edda watchman] [3 ......] [4 ......]   2 of 4: click a card           |  Safe room: The Counting     |
+- IN  ----------+ +- IN  ----------+ +----------------+ +----------------+ +----------------+  |    House       [Count. 72]   |
|Corin  (smith)  | |Edda (watchman) | |Fenn (dockhand) | |Gisa  (priest)  | |Hale  (miller)  |  |  At the heart: someone not   |
|Market          | |Watch           | |Docks (turned)  | |Temple          | |Mills  z tired  |  |    in the Ledger [grievance] |
|HP18 A6 G2 S4   | |HP20 A5 G4 S3   | |HP16 A5 G1 S6   | |HP12 A3 G1 S5   | |HP15 A5 G2 S4   |  |                              |
|Hammer: stun    | |Hold: guard     | |Hook: pull      | |Mend: heal 6    | |Grind: heavy    |  | Each open hollow adds +15.0  |
|hardy, grim     | |lucky, slow     | |quick, scar:limp| |tireless, frail | |scavenger, dour |  | to the Dreamer at every dusk |
|50% tomorrow:   | |50% tomorrow:   | |50% tomorrow:   | |works 100%:     | |50% tomorrow:   |  | until its heart is cleared.  |
|Market -1 coin  | |Watch -0 coin   | |Docks make 0    | |tireless        | |Mills -2 grain  |  |                              |
+----------------+ +----------------+ +----------------+ +----------------+ +----------------+  |                              |
... 15 more cards below (scroll). Dead citizens are absent. z marks the exhausted.              |                              |
                                                                                                +------------------------------+
================================================================================================================================
 [Send nobody]  asks first: "+15.0 Dreamer at every dusk until cleared,          Corin and Edda work at half strength tomorrow.
 for each of 2 open hollows. Send nobody?"  [Yes, nobody] [Back]                    [ SEND THE PARTY INTO THE MARKET  (Space) ]
================================================================================================================================
```

- The village stays, smaller and in a dusk palette. The turning district changes into a hollow with a tween; the Dreamer's line appears as large type over the Lid; the meter rises in labelled parts.
- Open hollows are clickable on the map and in the inspector's list. The chosen one is outlined and named in the primary button.
- The party picker is a grid of citizen cards, five across, scrolling. A click moves a citizen into or out of the four slots. Each card's last two lines are the cost of sending them, from a sim query.
- "Send nobody" asks first when a hollow is open, and states the cost. On a quiet night the button reads "Let the night pass" and asks nothing.

### 3.4 Hollow map (night)

```
================================================================================================================================
 day > dusk > [NIGHT] > dawn            THE DREAMER  57.1 / 100                       coin 24   grain 31   timber 12  [Ledger 2]
 o o M o D# o M@ . . . . . . . . . . . .[##############################............:] bone 3    masks 0    cap 1
================================================================================================================================
 THE HOLLOW OF THE MARKET           shallow  -------------------------------->  the heart       +- BUTCHERS' ROW --------------+
                                                                                                | Why this room exists:        |
                                                                                                |  [it is the Market]          |
 depth 0       1                2               3             4              5             6    |                              |
                                                                                                | WHAT HAPPENED HERE           |
                           PARTY                                                                |  Gaunts x3   [Supply 31]     |
                       .--> [x] ---.                                   .--> [x] ---.            |  all three fell              |
                       |  Butchers' |                                  |   Fish     |           |  Fenn went down              |
                       |    Row     |                                  |   Slabs    |           | LOOT                         |
  [E] -----> <!> ------+            +---> [x] -------> (+) ------------+            +---> {H}   |  (bone) hungerbone x3        |
 Empty      Empty      |            |   *lit*                          |            |   The     |                              |
 Square     Granary    |            |   Weigh-       Counting          |            |   Factor's| NEXT (hover or click a room) |
 (done)     (done)     '--> [x] ---'    House         House            '--> [x] ---'    Table   |  The Weigh-House   fight     |
                         Chandlers'                                       Cloth Hall            |   [it is the Market]         |
                            Row                                                                 |   not entered yet            |
                                                                                                |                              |
                                                                                                | EARLIER TONIGHT              |
 [E] entry   [x] fight   <!> hazard   (+) safe room   {H} the heart                             |  The Empty Granary  hazard   |
 Lit rooms are reachable: click one to go deeper. Cleared rooms are dimmed.                     |   [Granary 22]  -4 HP each   |
                                                                                                |                              |
                                                                                                |                              |
+- The party ----------------------------------------------------------------------------------+|                              |
| Corin smith             Edda watchman           Fenn dockhand           (empty slot)         ||                              |
| HP ######.. 13/18       HP ####.... 9/20        HP ........ DOWNED                           ||                              |
| ability ready           burning 2               may not wake                                 ||                              |
|                                                                                              ||                              |
|                                                                                              ||                              |
+----------------------------------------------------------------------------------------------++------------------------------+
================================================================================================================================
 [Go home]  The Market stays turned: it makes nothing and adds                                   Click a lit room to go deeper.
 +15.0 to the Dreamer each dusk. Cleared rooms stay cleared.                               [ DEEPER: THE WEIGH-HOUSE  (Space) ]
================================================================================================================================
```

Rooms are placed by depth, one column per depth, so the entry is on the left and the heart on the right. Each room kind has its own shape and icon. The party is a token on its room. Reachable rooms are lit and clickable. Hover gives a room's cause chip; click on a room that is not reachable opens it in the inspector.

### 3.5 Combat

```
================================================================================================================================
 day > dusk > [NIGHT] > dawn            THE DREAMER  57.1 / 100                       coin 24   grain 31   timber 12  [Ledger 2]
 o o M o D# o M@ . . . . . . . . . . . .[##############################............:] bone 3    masks 0    cap 1
================================================================================================================================
 THE WEIGH-HOUSE, in the hollow of the Market                                   ROUND 3 OF 12   +- THE FIGHT ------------------+
+- This round, fastest first ------------------------------------------------------------------+| TARGET: HOLLOW-BELLY         |
| Fenn done   Gaunt A done   >> CORIN <<   Gnawer   Edda   Gaunt B   Hollow-Belly (hooked: last)|  A larder with legs. Empty.  |
| citizen     enemy          acts now      enemy    citizen enemy    enemy                     ||  HP 21/24  Atk 7  Grd 1  Spd 2
+----------------------------------------------------------------------------------------------+|  Why: [Supply 31]            |
                                    NEXT  /> Lunge at Fenn        NEXT  /> Strike Edda          |  Next: gorges on Corin (9)   |
 +----------------------------+     THEN  /> Strike Corin         THEN  \/ Gnaw Edda's guard    |  Then: strikes Fenn          |
 | CORIN  smith   <- acting   |     +- Gaunt A ----------------+  +- Gnawer ------------------+ |  hooked: acts last           |
 | HP ######.. 13/18          |     | HP ##.... 3/9            |  | HP ###### 12/12           | |                              |
 | Hammer ready               |     | [Supply 31]              |  | [Supply 31]               | | LOG (newest last, scrolls)   |
 +----------------------------+     +--------------------------+  +---------------------------+ |  Round 3.                    |
 +----------------------------+                                                                 |  Fenn hooks the Hollow-Belly |
 | Edda  watchman             |                                                                 |   for 4.                     |
 | HP ####.... 9/20           |     NEXT  /> Strike Corin         NEXT  !! Gorge on Corin       |  Gaunt A lunges at Fenn      |
 | braced, holding Corin      |     THEN  /> Lunge at Fenn        THEN  /> Strike Fenn          |   for 3.                     |
 +----------------------------+     +- Gaunt B ----------------+  +- HOLLOW-BELLY (larger) ---+ |  Round 2.                    |
 +----------------------------+     | HP ##### 8/9             |  | HP ########## 21/24       | |  Edda holds Corin.           |
 | Fenn  dockhand             |     | [Supply 31]              |  | [Supply 31] hooked        | |  The Gnawer strikes Edda     |
 | HP ##...... 4/16           |     +--------------------------+  |                           | |   for 2.                     |
 | Hook resting (1)           |                                   +---------------------------+ |  Corin strikes Gaunt A       |
 +----------------------------+     Hover a target: "Hammer: 4 damage, stuns it".               |   for 5.                     |
                                    Intents:  /> strike   [] guard   ^^ buff   !! special       |                              |
+- Corin's turn: pick an action, then a target ------------------------------------------------+|                              |
| [1 STRIKE]         a plain blow: Attack minus its Guard                                      ||                              |
| [2 HAMMER]         hit and stun: it loses its next action                                    ||                              |
| [3 BRACE]          take 3 less from every blow until your next turn                          ||                              |
| arrow keys move the target ring, Space confirms. A resting ability is disabled and says why. ||                              |
+----------------------------------------------------------------------------------------------++------------------------------+
================================================================================================================================
 Strike armed: click an enemy.

================================================================================================================================
```

- The initiative track is the sim's own order for this round, with who has acted, who acts now and who goes last.
- Each enemy is a shape sized by tier, in its family colour, with the boss clearly larger. Its two intents sit above it, larger than anything else on it: icon, short label, target.
- Acting is two clicks: an action, then a target. Brace and Heave need no target and act at once. Hovering a target shows the exact effect, from a sim query; combat damage has no dice.
- The log is in the inspector. Each line names who did what to whom.

### 3.6 Dawn report

```
================================================================================================================================
 day > dusk > night > [DAWN]            THE DREAMER  57.1 / 100                       coin 24   grain 31   timber 12  [Ledger 2]
 o o M o D# o M* @ . . . . . . . . . . .[##############################............:] bone 3    masks 0    cap 1
================================================================================================================================
 NIGHT 7: WHAT HAPPENED, AND WHY                                                                +- WHY (click any chip) -------+
+- 1  What turned, and why -------------------+ +- 2  Who went in, and the way they took ------+| [Supply 31]                  |
| THE MARKET TURNED at Neglect 46.            | | Corin, Edda, Fenn into the Market.           || Market Supply was 31 when    |
| [Supply 31] [Granary 22] [Upkeep 78]        | | [E]--<!>--[x]--[x]  .  (+)  .  {H}           || the Market turned.           |
| [Order 83]                                  | |  in  -4HP  won  won   not reached            ||                              |
|                                             | | They went home from the Weigh-House.         || It bred: Gaunts x3, a Gnawer |
| The Docks were still turned from night 5.   | | The heart was not cleared.                   || and a Hollow-Belly.          |
|                                             | |                                              ||                              |
|                                             | |                                              || Today Market Supply is 31    |
+---------------------------------------------+ +----------------------------------------------+| (a turned district is frozen |
+- 3  Loot and materials ---------------------+ +- 4  The cost --------------------------------+| as the dream took it).       |
| (bone) hungerbone x5                        | | Fenn   DIED        Docks lose a dockhand     ||                              |
| (coin) nothing: the heart holds the coin    | | Edda   scarred     limp: -1 Speed, for good  || [Show it in the city]        |
| (note) Note 2 of 5, in the Counting House   | | Corin  exhausted   Market makes 1 less coin  ||                              |
|                                             | | Edda   exhausted   Watch makes no less       ||                              |
|                                             | |                                              ||                              |
|                                             | |                                              ||                              |
+---------------------------------------------+ +----------------------------------------------+|                              |
+- 5  The Dreamer ----------------------------+ +- 6  New in the Ledger -----------------------+|                              |
| 37.5  ------------------------->  57.1      | | Gaunt          first met   [Supply 31]       ||                              |
| +4.6   the Market turned                    | | Gnawer         first met   [Supply 31]       ||                              |
| +15.0  the Docks are still turned           | | Hollow-Belly   first met   [Supply 31]       ||                              |
|                                             | | The Empty Granary (hazard) [Granary 22]      ||                              |
| "It is warm under the granary."             | |                                              ||                              |
| Two hollows are open: +30.0 tonight.        | | 4 new of 42. The Ledger now holds 4.         ||                              |
|                                             | |                                              ||                              |
|                                             | |                                              ||                              |
+---------------------------------------------+ +----------------------------------------------++------------------------------+
================================================================================================================================
                                                                                  Today's changes glow on the map for a moment.
                                                                                                           [ MORNING  (Space) ]
================================================================================================================================
```

Six sections, built from event kinds and never from matching strings. Section 2 draws a small copy of the hollow map with the path taken. "Morning" returns to the city, where the districts that changed overnight glow for a moment.

### 3.7 Ledger

```
 THE LEDGER     passed from warden to warden. It grants nothing but knowledge.            4 of 42 known    [Close (Esc)]

 [ENEMIES 3/9]   Hazards 1/15   Hearts 0/18   Notes 2/5
================================================================================================================================
 HUNGER  bred by low Supply, drops hungerbone
 +- Gaunt ------------------------------+  +- Gnawer -----------------------------+  +- Hollow-Belly -----------------------+
 | (H) Hunger, lesser                   |  | (H) Hunger, common                   |  | (H) Hunger, greater                  |
 | Thin, quick, and never full.         |  | It eats what holds things up.        |  | A larder with legs. Empty.           |
 | First met: tenure 1, the Market      |  | First met: tenure 1, the Market      |  | First met: tenure 1, the Market      |
 | Why: [Market Supply was 31]          |  | Why: [Market Supply was 31]          |  | Why: [Market Supply was 31]          |
 | Met 3 times                          |  | Met once                             |  | Met once                             |
 |                                      |  |                                      |  |                                      |
 +--------------------------------------+  +--------------------------------------+  +--------------------------------------+

 RIOT    bred by low Order, drops ash-masks
 +- ? lesser ---------------------------+  +- ? common ---------------------------+  +- ? greater --------------------------+
 |    .-.                               |  |    .-.                               |  |    .-.                               |
 |   ( ? )   silhouette                 |  |   ( ? )   silhouette                 |  |   ( ? )   silhouette                 |
 |    '-'                               |  |    '-'                               |  |    '-'                               |
 | Not met yet.                         |  | Not met yet.                         |  | Not met yet.                         |
 | Let Order fall to meet it.           |  | Let Order fall to meet it.           |  | Let Order fall to meet it.           |
 |                                      |  |                                      |  |                                      |
 +--------------------------------------+  +--------------------------------------+  +--------------------------------------+

 ROT     bred by low Upkeep, drops blackcap
 +- ? lesser ---------------------------+  +- ? common ---------------------------+  +- ? greater --------------------------+
 |    .-.                               |  |    .-.                               |  |    .-.                               |
 |   ( ? )   silhouette                 |  |   ( ? )   silhouette                 |  |   ( ? )   silhouette                 |
 |    '-'                               |  |    '-'                               |  |    '-'                               |
 | Not met yet.                         |  | Not met yet.                         |  | Not met yet.                         |
 | Let Upkeep fall to meet it.          |  | Let Upkeep fall to meet it.          |  | Let Upkeep fall to meet it.          |
 |                                      |  |                                      |  |                                      |
 +--------------------------------------+  +--------------------------------------+  +--------------------------------------+

 Hazards: 6 district rows, one card per building. Hearts: 6 district rows by 3 grievances. Notes: 5 pages and the last page.
```

Tabs: Enemies (9), Hazards (15), Hearts (18), Notes. Forty-two entries in all. A known entry shows its name, its family or district icon, the cause that first produced it, the tenure it was first met and how often. An unknown entry is a silhouette with "?" in its own slot, so the gaps are visible. Hearts is a grid of six districts by three grievances. Notes shows the pages found and, once all five are found, the last page.

### 3.8 Title

```
                                              H O L L O W   W A R D


                              You are the warden of a walled city built as a lid over
                              something that dreams.


                                              +--------------------------------+
                                              | Take the keys: a new tenure    |
                                              +--------------------------------+

                                              +--------------------------------+
                                              | Continue the saved tenure      |
                                              +--------------------------------+

                                              +--------------------------------+
                                              | Ledger            4 of 42      |
                                              +--------------------------------+


                                              Wardens before you: 3. One kept the lid on.
```

### 3.9 Letter

```
                              +- THE LAST WARDEN'S LETTER ---------------------------------------+
                              |                                                                  |
                              |                                                                  |
                              |   To whoever holds the keys after me.                            |
                              |                                                                  |
                              |   (the seven lines of the letter, centred on a page              |
                              |    680 px wide, one paragraph each, in the display face)         |
                              |                                                                  |
                              |                                                                  |
                              |                                                                  |
                              |                                                                  |
                              |                                                                  |
                              |                                                                  |
                              |                                                                  |
                              |                                                                  |
                              |                                                                  |
                              |                                                                  |
                              |                                                                  |
                              |                                                                  |
                              |                                                                  |
                              |                                                                  |
                              |                                                                  |
                              |                                                                  |
                              |                                                                  |
                              |                                                                  |
                              |                    +-------------------------+                   |
                              |                    |  Take the keys (Space)  |                   |
                              |                    +-------------------------+                   |
                              |                                                                  |
                              +------------------------------------------------------------------+
```

### 3.10 Summary

```
 T H E   L I D   B R O K E

 Nights survived 13 of 20        The Dreamer 100.0 of 100        Citizens alive 16 of 20

+- The tenure, night by night -------------------------------------------------------------------------------------------------+
|  1   2   3   4   5   6   7   8   9   10  11  12  13  14  15  16  17  18  19  20                                              |
|  o   o   M   o   D   o   M   Te  M   Mi  M   W   M   .   .   .   .   .   .   .                                               |
|          ok      open    ok  ok  open    open        lid                                                                     |
| o quiet   letter: the district that turned   ok: cleared   open: left open   lid: the lid broke                              |
+------------------------------------------------------------------------------------------------------------------------------+
+- The Dreamer over the tenure ------------------------------+ +- The chronicle -----------------------------------------------+
| 100 |- - - - - - - - - - - - - - - - - - -x  the lid       | | Nights 1 and 2 were quiet.                                    |
|     |                                 ___/                 | |                                                               |
|  75 |                            ____/                     | | On night 3 the Market turned: its Supply was 31 and the       |
|     |                       ____/                          | | Granary was in ruins. Corin, Edda and Fenn went in and        |
|  50 |                 _____/                               | | cleared the heart.                                            |
|     |            ____/                                     | |                                                               |
|  25 |      _____/                                          | | (one paragraph per night that was not quiet; scrolls)         |
|     | ____/                                                | |                                                               |
|   0 +----+----+----+----+----+----+----+----+----+----+    | |                                                               |
|     1    3    5    7    9    11   13   15   17   19   night| |                                                               |
|                                                            | |                                                               |
| Steps are labelled where a hollow was left open.           | |                                                               |
|                                                            | |                                                               |
|                                                            | |                                                               |
+------------------------------------------------------------+ +---------------------------------------------------------------+


 The next warden inherits a reshuffled city and the Ledger. Nothing else.



                                                                                  [Ledger (L)]   [ HAND ON THE KEYS  (Space) ]
```

The night track and the Dreamer chart are both read from the event log. The chart is drawn with `DrawPolyline`.

## 4. The city map

The map is drawn in a fixed 960×600 space and scaled to the stage. Positions are a table in `game/citymap.go`. North is up.

| Thing | Bounds (x, y, w, h) | Why it is there |
| --- | --- | --- |
| Water | 0, 0, 84, 450 | A strip of harbour along the west edge |
| Wall | 88, 14, 860, 432 | Rings the city; a gate in its east side at y 334 |
| River | In at the north wall at x 341, south to y 216, then west to the harbour | Passes two sides of the Mills |
| The Lid | Centre 452, 330; radius 56 | The centre of the city |
| Mills | 100, 26, 230, 180 | North-west, in the bend of the river; wheels drawn on the water |
| Temple | 352, 26, 220, 180 | Due north of the Lid, a short path between them |
| Tenements | 596, 26, 340, 170 | Packed into the north-east corner, against two walls |
| Docks | 100, 232, 230, 204 | On the harbour; piers reach into the water |
| Market | 530, 232, 200, 204 | On the road from the gate to the Lid, just inside the gate |
| Watch | 746, 232, 190, 204 | At the gate; the gatehouse is drawn on the wall itself |
| Below the wall | 0, 456, 960, 144 | Lens switcher, steward tray, event card, Tonight panel |

A road runs from the gate west through the Watch and the Market to the Lid.

Each district region is one `Control` with a custom `Draw` and its own hit shape, so the engine's hit test, drag and drop and the mouse smoke test all see it. Inside it:

- **Fill** tinted by Neglect: good, warn, danger. At 40 and above the outline doubles and the fill is hatched, because 40 is where a district can turn. The Neglect number is always printed, so colour is never the only signal.
- **Plaque:** name, Neglect, three need bars with need icons.
- **Buildings** in fixed spots: a house shape each, with a condition bar. Ruined (below 30): dark, a crack, a hazard badge. Kept (70 or more): a lit window, a safe-room badge. Worn in between. A ring if warded.
- **Key figure:** a marker with the icon of their grievance.
- **Residents:** small figures with a job glyph. Full when working, dimmed with a "z" when exhausted, a notch when scarred, crossed out when dead.
- **Output badge:** "+4 coin".
- **Posted stewards:** the token and its label, "+30 Supply, +15 Granary", from the forecast.

Buildings, residents, the key figure and steward tokens are small child controls, so each has its own tooltip and click.

A turned district is redrawn as a hollow: the Dreamer's violet, crack lines, dark buildings, the plaque "TURNED, night N" and the line "makes nothing, +15 Dreamer each dusk". It stays clickable; its inspector shows what the Ledger knows of its hollow.

The Lid shows cracks in proportion to the Dreamer: one crack per 10 points, drawn from a fixed list so they never jump about.

**Lenses** recolour the regions and change no state: Neglect (default), Supply, Order, Upkeep, Output, People. The need lenses tint by that need and print its value large. Output prints what each district makes. People prints how many are working, exhausted and dead.

**Stewards.** An idle token waits in the tray. Drag it onto a district, or click it (or press 1, 2 or 3) and then click a district. Both end in `press("assign:<steward>:<district>:-1:-1")`. Clicking a posted token opens the need and building choices and "Recall" in the inspector.

## 5. View models (`game/model`)

Pure Go, no engine imports, covered by `go test`. One builder per screen: it takes the `sim.Game`, the Ledger and the view choices, and returns plain data. The engine layer draws view models and wires input; it never reads `sim.State` itself.

Shared pieces:

```go
type Action struct {      // anything clickable that does something
    ID       string       // "end-day", "assign:0:market:-1:-1"
    Label    string
    Enabled  bool         // the rules accept its command now
    Reason   string       // the rule's own words when they do not
    Shortcut string       // "E"
    Cost     Cost         // icons on the button
}
type Chip struct { Cause sim.Cause; Text string; Need content.Need; Building int; District content.DistrictID }
type Level int            // Good, Warn, Danger: always paired with a number, icon or word
type CitizenCard struct { ID int; Name string; Job content.JobID; Home content.DistrictID
    HP, MaxHP, Attack, Guard, Speed int; Ability, AbilityText string
    Traits, Scars []string; WorkPct int; Exhausted, Downed, Dead bool }
```

| View model | Built from | Carries |
| --- | --- | --- |
| `TopBar` | state, log, forecast | `Loop` (Day, Dusk, Night, Dawn), `Night`, `Track [20]NightPip`, `Dreamer{Tenths, Max, Ghost}`, stores, materials, Ledger badge |
| `NightPip` | log | night, `Quiet` or the district that turned, `Cleared` or `LeftOpen`, the Dreamer after it, `Current` |
| `City` | state, Ledger, choices | `Districts [6]DistrictView`, `Lid`, `Forecast`, `Stewards [3]StewardView`, `Event`, `Decrees []Action`, `Workshop Action`, `EndDay Action`, `Lens`, `Total` output |
| `DistrictView` | state, forecast | name, selected, `Turned` and since when, Neglect and its `Level`, `CanTurn`, three `NeedView`, `[]BuildingView` (condition, `Ruined`, `Kept`, `Warded`), `Figure` (title, name, grievance), `[]ResidentView`, `Output`, `TurnsTonight`, the lens value |
| `Forecast` | `sim.Forecast` | the district that turns or none, its Neglect, cause chips, the rise in labelled parts, the total, `LidBreaks`, the one-line text |
| `StewardView` | state, forecast | name, idle or where, `Plan` text ("+30 Supply, +15 Granary"), `Armed`, its actions |
| `Inspector` | choices | one of `DistrictPanel`, `HollowPanel`, `RoomPanel`, `EnemyPanel`, `CitizenPanel`, `CausePanel`, `DreamerPanel` |
| `DistrictPanel` | state, Ledger | Neglect causes as bars, largest first; needs with decay and what each breeds; buildings with what each becomes and the Ward action; "if it turned tonight" preview lines with chips; resident rows; steward choices |
| `Workshop` | state, content | `[]Chain{Needs, Families, Materials, Held}` each with its `[]UpgradeView{Name, Cost, Text, Owned, Action}` |
| `Dusk` | state, Ledger, choices | the dream line, rise parts, what turned with chips, `[]HollowChoice` (age, rooms, preview lines, chosen), `[]PartyCard` (a `CitizenCard`, `Picked`, `Tomorrow` cost text, action), four slots, `Send Action`, `StayHome Action` with its confirmation text |
| `HollowMap` | state, recent events | `[]RoomView` (kind, name, depth, row, chip, visited, cleared, here, reachable, `Advance Action`), edges, current-room panel, party strip, `GoHome Action` with its cost |
| `Combat` | state, recent events | header, `[]InitiativeSlot`, `[]EnemyView` (tier, boss, family, HP, statuses, chip, two `IntentView{Class, Label, Target}`), party, the acting citizen's `[]Action`, armed action, `[]Target` each with its preview text, log lines |
| `Report` | tonight's events, state | six sections as data: `Turned`, `Expedition` (party, path as room views), `Loot`, `Costs []CostLine`, `Dreamer` before and after with parts, `LedgerNew` |
| `Codex` | Ledger, content | four tabs; 42 `EntryView` (known or silhouette, slot, name, icon, first cause chip, tenure, times met); notes and the last page |
| `Title`, `Letter`, `Summary` | Ledger, log | warden counts; the letter; outcome, counts, night track, Dreamer series for the chart, chronicle |
| `Hint` | screen, Ledger, choices | the text, the element it points at, dismissed or not |

`actionID` and `offers` move from `game/` into `game/model`: both are pure. Every `Action` is built by one function that applies the command to a copy of the state and keeps the rule's reason. There is no second copy of a rule anywhere in `game/`.

## 6. Read-only queries added to `internal/sim`

Each is pure: it takes the state by value or reads through a pointer, changes nothing, and draws from no stream in the real state. Each gets a test that encodes the state before and after and compares them, streams included.

```go
// Forecast says what the end of the day and the dusk after it would do if the
// day ended now. It runs the real day tick and the real dusk on a copy.
// An unanswered event card is left unanswered: its effects are not guessed.
func Forecast(s State) DayForecast

type DayForecast struct {
    Stewards  [content.NumStewards]StewardPlan   // what each posted steward will do
    Output    [content.NumDistricts]content.Cost // what each district will make today
    Turned    content.DistrictID                 // NoDistrict: a quiet night
    Neglect   int                                // the turning district's Neglect at dusk
    Causes    []NeglectCause                     // largest first
    Before    int                                // the Dreamer now, in tenths
    After     int                                // and after tonight
    Rise      []Rise                             // the rise in parts
    LidBreaks bool
}

type StewardPlan struct {
    Posted       bool
    District     content.DistrictID
    Need         content.Need // resolved: the lowest, if the post says "lowest"
    NeedGain     int          // after the cap at 100
    Building     int          // resolved: the worst, if the post says "worst"
    BuildingGain int
}

// FightCost says what sending a citizen out tonight costs the city tomorrow:
// their work rate after a fight, and the output their home district loses at
// its needs as they stand.
func FightCost(s State, citizen int) WorkCost

type WorkCost struct {
    WorkPct int          // their work rate tomorrow, in percent
    Lost    content.Cost // per resource
}

// PreviewAct says what the acting citizen's move would do, before any enemy
// answers. It applies the command to a copy and reads the result.
func PreviewAct(s State, action ActionKind, target int) (ActPreview, error)

type ActPreview struct {
    Blows  []Blow // one per enemy hit
    Healed int    // for Mend
}
type Blow struct{ Enemy, Damage int; Falls bool }

// Initiative is this round's order as the fight will play it.
func (s *State) Initiative() []Turn

type Turn struct {
    Actor
    Done bool // has acted this round
    Now  bool // acts now
    Out  bool // fallen since the order was set: will be skipped
}
```

Notes on each:

- **`Forecast`** uses the same private functions `endDay` uses, on a clone, so it cannot drift from the rule. A tie for the most neglected district is broken on the clone's copy of the dusk stream, which is the draw the real End Day will make, so the forecast names the right district. It touches nothing about tomorrow: the next event card is drawn at dawn, not at dusk. Test: on 3 seeds, at every day of a tenure and after every steward and decree command, `Forecast` then End Day agree on the district, the Neglect, the causes and every part of the rise.
- **`FightCost`** sets one citizen exhausted on a clone and compares `Output`. Tomorrow's needs are not known at dusk, so the card says "about".
- **`PreviewAct`** needs no new arithmetic: `Apply` on a clone, then the first `citizen-acted` event and the `enemy-fell` events before any enemy acts.
- **`Initiative`** reads `Fight.Order` and `Fight.Turn`, which are already state.

The tenure track, the Dreamer chart and the report read the event log directly in `game/model`. The "if it turned tonight" preview keeps using `GenerateHollow` with a throwaway stream, as today.

## 7. Actions and input

Every clickable thing that changes anything registers its action id and its control. `App.press(id)` stays the single path for a click, a key, a drop and autoplay.

| Id | Where | Notes |
| --- | --- | --- |
| `select:<district>` | district region | view choice |
| `steward:<n>` | steward token | arms the steward; also keys 1 to 3 |
| `assign:<n>:<district>:<need>:<building>` | district region while a steward is armed; a drop; inspector choices | sends the command |
| `recall:<n>` | inspector | |
| `lens:<name>` | lens switcher | view choice |
| `chip:<cause id>` | every cause chip | selects and highlights in the city |
| `choice:<n>`, `decree:<slug>[:<district>]`, `end-day` | event card, action bar | as today |
| `workshop`, `close-drawer`, `upgrade:<slug>[...]` | action bar, drawer, inspector | replaces `upgrades` and `close-upgrades` |
| `hollow:<district>` | map region and inspector list at dusk | view choice |
| `pick:<citizen>` | party card | view choice |
| `send-party` | action bar | |
| `ask:stay-home`, `stay-home` | action bar, then the confirmation | on a quiet night `stay-home` is on the bar directly |
| `advance:<room>`, `go-home` | room on the map, action bar | |
| `arm:attack`, `arm:ability` | combat actions | view choice: which action waits for a target |
| `act:<action>:<target>` | enemy or ally while an action is armed; Brace and Heave directly | sends the command |
| `close-report`, `ledger`, `close-ledger`, `tab:<name>`, `new-tenure`, `continue`, `read-letter`, `dismiss-hint` | as named | |

Keyboard: E ends the day; 1 to 3 arm a steward, or pick an action in combat; Tab and Shift-Tab cycle districts; Esc closes the drawer, the overlay or disarms; L opens the Ledger; Space presses the primary action; arrow keys move the target in combat. Each key calls `press` with the id it stands for, and each button's tooltip shows its key.

## 8. Keeping the screen honest

The shell's nodes persist between commands, so hover, scroll position and tweens survive. The rule that replaces "rebuild everything" is:

1. The screen is a fixed set of **regions**: top bar, stage, inspector, action bar, drawer, overlay.
2. After every command and every change of a view choice, `App` builds fresh view models for all regions.
3. A region whose view model equals the last one (`reflect.DeepEqual`) is left alone. A region whose view model differs is rebuilt from that view model alone. Nothing reads the old nodes.
4. A tween may carry a value from where it was to where the view model says it is. It always ends on the view model's value, and ends at once under autoplay.

Enforcement: under `--autoplay`, `--autoplay-full` and `--autoplay-mouse`, after every press, each region is also built fresh off-screen from its view model, and a structural dump of the fresh tree (class, text, tooltip, enabled, colour, position and size for fixed-position children, and the draw list for drawn regions) is compared with a dump of the live one. Any difference fails the run and prints both. So the smoke tests prove, at every step of a whole tenure, that what is on screen is what a fresh build would show. This is recorded in `DECISIONS.md` when U1 builds it.

View choices live in `App` and are never saved: selected district, lens, armed steward, chosen hollow, party, armed action, target, open drawer, Ledger tab, inspector subject, dismissed hints.

## 9. Tests and checks

- `make check`, `make smoke`, `make smoke-full`, `make balance`: all must pass after every milestone, and `make balance` must print exactly what it prints on `main`. U0 saved that output as `cmd/balance/testdata/balance-main.txt`, and `make balance-same` fails on any difference.
- **View-model tests** (`game/model`, plain `go test`): every generated room, enemy, boss and preview line in every view model carries a cause; the forecast in the city view model matches what End Day then does; the glance-test facts are present in `City` for 3 seeds at 5 points in a tenure; every move has an intent class; all 42 Ledger slots appear in `Codex`; action ids stay distinct.
- **Query tests** (`internal/sim`): each query leaves the state unchanged, streams included; `Forecast` agrees with End Day.
- **Lint:** a new depguard rule keeps graphics.gd out of `game/model`.
- **`make smoke-mouse`** (`--autoplay-mouse`): the short smoke script, but each press moves the mouse to the control that carries the action id, checks the engine's hit test finds that control, and clicks. It also drags one steward token onto a district. It fails if a click lands on nothing or on the wrong control.
- **`make shots`:** every screen at 1280×720 and 1920×1080, plus 1440×900, plus three late-tenure states set up by playing a seeded tenure forward: three open hollows at dusk, a four-enemy fight with a boss, a city with dead and scarred citizens and two turned districts. I look at every image before calling a milestone done.
- `make smoke-full` over nine seeds: see question 2.

## 10. Files

```
internal/sim/forecast.go, query.go      the four queries, with tests
game/model/                             view models and their tests; action.go holds actionID and Offer
game/tokens.go, icons.go, widgets.go    the design system
game/shell.go, regions.go               the shell, the region rule, the dump check
game/citymap.go                         positions, region drawing, lenses, steward drag and drop
game/screen_*.go                        one file per screen, drawing a view model
game/input.go, tween.go                 keys and the mouse; the tween helper
game/autoplay.go, autoplay_mouse.go     the smoke tests
game/spike.go                           the U0 spike; removed when the mouse smoke test replaces it
```

`game/` stays the only package that imports graphics.gd.

## 11. Milestones

As in the prompt, U1 to U6, each ending with every check passing, `PROGRESS.md` and `DECISIONS.md` updated, and a commit. One change of order I propose: the action registry, the region dump check and `--autoplay-mouse` are built in U1 with the shell, and each later milestone extends the mouse script to its new screens. Hit-testing problems then show up as each screen is built, not all at once in U6.

## 12. Questions for the go-ahead

Each has a default. I take the defaults unless told otherwise.

1. **The forecast while today's event is unanswered.** End Day is refused until the card is answered, so "apply End Day to a copy" has nothing to say for the first minutes of every day. Default: `sim.Forecast` runs the day tick with the card left unanswered and the panel says "as things stand". The alternative is no forecast until the card is answered.
2. **The nine smoke-full seeds.** `PROGRESS.md` says nine seeds passed but does not list them, and nor does the git history. Default: 20261126 (the smoke test's own seed) and 1 to 8, written into the Makefile as `make smoke-full` and into `PROGRESS.md`.
3. **A fourth screenshot size.** Default: add 1440×900 to `make shots`, for the reason in section 2.
4. **The mouse smoke test from U1, not U6.** Default: yes, as in section 11.
5. **Upkeep's colour.** Default: verdigris, replacing today's green, as in section 2.
6. **A bundled display font.** Default: IM Fell English (OFL) for headings and the Dreamer; the engine's built-in face for the rest.
