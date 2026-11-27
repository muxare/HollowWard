package content

import (
	"fmt"
	"strings"
)

// OpeningLetter is the previous warden's last letter, shown when a tenure
// begins.
var OpeningLetter = []string{
	"To whoever holds the keys after me.",
	"The city is a lid. I was told this on my first day and did not believe it either.",
	"You have three stewards and six districts. That is not an oversight. It is the job.",
	"What you neglect by day, it takes at dusk. What it takes, it remakes out of what was missing.",
	"Send people in. They will come back tired, or marked, or not at all. Send them anyway.",
	"I have pinned notes where I think you will need them. They are short. I had less time than I expected.",
	"I kept a Ledger of what grows from what. It is yours now. It is the only thing I can leave you.",
	"I can hear it turning over. I am going down to look.",
}

// Lesson is a note in the previous warden's hand, pinned where the new warden
// will need it. Voice is a line of their own tenure. Do is the one thing the
// note asks the new warden to try, in plain words. Each note teaches one rule
// of the game, and the game shows it the first time that rule matters.
type Lesson struct {
	Slug  string
	Voice string
	Do    string // may hold {turn}, {ruin} and the like: Instruction fills them from the tuning
}

// Lessons are the previous warden's notes, in the order a tenure tends to
// need them. Read in that order they are also that warden's tenure, in brief.
var Lessons = []Lesson{
	{"stewards",
		"Ilse, Odo and Brann were here before me and will be here after you. Three stewards for six districts. I asked for a fourth every year.",
		"Drag a steward onto a district, or click one and then the district."},
	{"tonight",
		"Each evening I wrote down which district I expected to lose. Then I moved one steward and wrote it again. Some evenings the name changed.",
		"This panel says what dusk will do if the day ended now. Post a steward and watch it."},
	{"neglect",
		"Below forty a district is only unhappy. At forty it is the dream's to take, and the dream takes the worst one first.",
		"The banner marks the district that will be at Neglect {turn} or more by dusk. Post a steward there and watch it."},
	{"turning",
		"It does not invent. Whatever the district went without is what walks there now, and whoever I failed most is waiting at the heart.",
		"The inspector lists what is inside and why. What the Ledger has not met stays unnamed."},
	{"party",
		"The first night I sent my best smith. She came back at dawn, and the forge stood cold until noon.",
		"Click one to four cards. Each says what that citizen's absence costs the city tomorrow."},
	{"hollow",
		"Inside it is still the district, only wrong. I knew every street and could not find my way.",
		"Gold-ringed rooms lead deeper. Clear the heart to win the district back. Go home and it stays turned."},
	{"fight",
		"They are not cunning. They show what they mean to do, the way a sleeper mutters before he turns.",
		"Read each enemy's next two moves. Then pick an action and click a target."},
	{"downed",
		"Down is not dead. I carried four home who woke and one who did not. The four were never quite whole again.",
		"At night's end each Downed citizen has a {death}% chance to die. Those who wake keep a Scar."},
	{"report",
		"I made myself count it every morning, before I let myself eat.",
		"Each chip is the piece of the city that caused something. Click one to see it on the map."},
	{"open",
		"I left the Docks open four nights because I was afraid for my people. It cost more of them than going in would have.",
		"A turned district makes nothing and adds {open} to the Dreamer every dusk until its heart is cleared."},
	{"ledger",
		"Write down what grew from what. It buys nothing but knowing. Knowing was all I ever had to spend.",
		"The Ledger names what it has met in later previews. It passes to the next warden."},
	{"workshop",
		"Bone from the hungry, masks from the rioters, blackcap from the rot. I began to look at a starving district the way a farmer looks at a field.",
		"Open the Workshop. Each upgrade shows which need to starve to pay for it."},
	{"buildings",
		"A roof I kept whole sheltered them when its district went. A roof I let fall, fell on them.",
		"Below {ruin} a building becomes a hazard room; at {haven} or more, a safe room. A steward mends one by {mend} a day."},
	{"decree",
		"I could sign one decree a day. Most days the stores would not bear even that.",
		"Decrees are paid from the stores. One that names a district applies to the district you have open."},
	{"quiet",
		"A quiet night is not a kind one. It turns over in its sleep whether you feed it or not.",
		"A quiet night still adds {quiet} to the Dreamer. A district that turns mildly adds about as much."},
	{"half",
		"Half way. I kept waiting for it to settle. It never once went back down.",
		"At {max} the lid breaks and the tenure ends. Nothing lowers the Dreamer. You can only slow it."},
}

// Instruction is the note's plain instruction, with the tuning's numbers in it.
func (l Lesson) Instruction() string {
	tenths := func(v int) string {
		if v%10 == 0 {
			return fmt.Sprint(v / 10)
		}
		return fmt.Sprintf("%d.%d", v/10, v%10)
	}
	return strings.NewReplacer(
		"{turn}", fmt.Sprint(T.TurnThreshold),
		"{ruin}", fmt.Sprint(T.RuinThreshold),
		"{haven}", fmt.Sprint(T.HavenThreshold),
		"{mend}", fmt.Sprint(T.StewardBuilding),
		"{death}", fmt.Sprint(T.DownedDeathPct),
		"{quiet}", tenths(T.DreamerQuiet),
		"{open}", tenths(T.DreamerPerOpenHollow),
		"{max}", tenths(T.DreamerMax),
	).Replace(l.Do)
}

// Fragments are the previous warden's notes, found one at a time in safe
// rooms. Finding all five unlocks ClosingText.
var Fragments = []string{
	"Third night. A hollow is not a ruin. It is the district, dreamed by something that only knows what the district lacked.",
	"The factor was in there. I knew his coat. He had not been paid in bread for a month, and that was all he was any more.",
	"I let the Mills starve for a week, on purpose, and harvested what came. It worked. I do not like how well it worked.",
	"The rooms we kept in repair stay kind, even down there. A swept floor is a sort of prayer.",
	"It is not angry. I want that written down. It is asleep, and we are the thing it is lying on.",
}

// ClosingText is unlocked when all five fragments have been found.
var ClosingText = []string{
	"The last page is in a different hand. Yours, perhaps, later.",
	"I went down. There is a room at the bottom with nothing missing from it. Every need at its mark, every wall plumb.",
	"It dreams that room too. It dreams it the way you dream of home.",
	"I do not think it wants to wake. I think it wants someone to keep the city so well that it never has to.",
	"I could not. Twenty nights is a long time. But the Ledger is thicker now. Keep it. Add to it. Hand it on.",
}

// DreamTiers are the Dreamer's nightly lines, grouped by how high the meter
// stands. DreamTierAt in tuning.go says where each group begins.
var DreamTiers = [][]string{
	{
		"It sleeps. You can tell by the quiet.",
		"Under the flagstones, something turns over.",
		"A long breath from below. Then nothing.",
		"The wells are still tonight.",
	},
	{
		"It dreams of a city. This one, nearly.",
		"Somewhere below, a door you do not have is opened.",
		"The dogs will not cross the market square.",
		"You hear your own name, said the way a stranger would say it.",
	},
	{
		"It dreams of you now. You are smaller there.",
		"The lamps lean toward the ground.",
		"Every bell in the city rings a little flat.",
		"It has started counting your stewards.",
	},
	{
		"It knows which districts you let go.",
		"The streets are warm underfoot.",
		"Its breath comes up through the drains.",
		"It dreams the walls thinner.",
	},
	{
		"It is nearly awake. It is being polite about it.",
		"The lid creaks. Everyone agrees it is the wind.",
		"It has stopped dreaming of the city. It is dreaming of the sky.",
		"There is light under the cobbles.",
	},
	{
		"It opens one eye.",
		"It says: enough.",
	},
}

// DreamLine is the Dreamer's line for a night, given the meter in points.
func DreamLine(points, night int) string {
	tier := 0
	for i, at := range T.DreamTierAt {
		if points >= at {
			tier = i
		}
	}
	lines := DreamTiers[min(tier, len(DreamTiers)-1)]
	return lines[night%len(lines)]
}
