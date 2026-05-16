package game

// Side represents which bank an entity is on
type Side string

const (
	Left  Side = "left"
	Right Side = "right"
)

// State holds the current position of all entities
type State struct {
	Farmer  Side   `json:"farmer"`
	Wolf    Side   `json:"wolf"`
	Goat    Side   `json:"goat"`
	Cabbage Side   `json:"cabbage"`
	Status  string `json:"status"`  // "playing", "won", "lost"
	Message string `json:"message"` // human-readable explanation
	History []string `json:"history"`
}

// NewState returns the initial game state (everyone on the left bank)
func NewState() State {
	return State{
		Farmer:  Left,
		Wolf:    Left,
		Goat:    Left,
		Cabbage: Left,
		Status:  "playing",
		Message: "Move the farmer and his cargo across the river. The boat can carry the farmer and one item.",
		History: []string{},
	}
}

// Move attempts to move the farmer across, optionally carrying one item.
// carry can be "wolf", "goat", "cabbage", or "none".
func (s *State) Move(carry string) bool {
	if s.Status != "playing" {
		return false
	}

	// Validate carry: the carried item must be on the farmer's side
	if carry != "none" {
		var itemSide Side
		switch carry {
		case "wolf":
			itemSide = s.Wolf
		case "goat":
			itemSide = s.Goat
		case "cabbage":
			itemSide = s.Cabbage
		default:
			return false
		}
		if itemSide != s.Farmer {
			return false
		}
	}

	// Determine destination
	dest := Right
	if s.Farmer == Right {
		dest = Left
	}

	// Move farmer
	s.Farmer = dest

	// Move carried item
	switch carry {
	case "wolf":
		s.Wolf = dest
	case "goat":
		s.Goat = dest
	case "cabbage":
		s.Cabbage = dest
	}

	// Record move
	desc := "Farmer crossed"
	if carry != "none" {
		desc = "Farmer crossed with " + carry
	}
	direction := "→"
	if dest == Left {
		direction = "←"
	}
	s.History = append(s.History, direction+" "+desc)

	// Check game over conditions
	s.evaluate()
	return true
}

// evaluate checks for win/lose conditions
func (s *State) evaluate() {
	// Win: all on the right bank
	if s.Farmer == Right && s.Wolf == Right && s.Goat == Right && s.Cabbage == Right {
		s.Status = "won"
		s.Message = "Congratulations! You successfully moved everyone across the river!"
		return
	}

	// Lose: wolf and goat on the same side without the farmer
	if s.Wolf == s.Goat && s.Goat != s.Farmer {
		s.Status = "lost"
		s.Message = "The wolf ate the goat while you were away. Game over!"
		return
	}

	// Lose: goat and cabbage on the same side without the farmer
	if s.Goat == s.Cabbage && s.Cabbage != s.Farmer {
		s.Status = "lost"
		s.Message = "The goat ate the cabbage while you were away. Game over!"
		return
	}

	s.Message = "The farmer is on the " + string(s.Farmer) + " bank. What do you want to carry next?"
}
