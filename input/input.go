package input

import (
	p8 "github.com/drpaneas/pigo8"
	"github.com/hajimehoshi/ebiten/v2"
)

// GBA-style button constants mapped to keyboard
// Arrows = D-pad, Z = A, X = B, A = L, S = R, Tab = Select, Enter = Start

type State struct {
	// Current frame
	Up, Down, Left, Right bool
	A, B, L, R            bool
	Select                bool // Start handled by pigo8 system menu

	// Previous frame (for detecting press/release)
	prevA, prevB, prevL, prevR    bool
	prevSelect                    bool
	prevUp, prevDown, prevLeft, prevRight bool

	// L tap detection
	lHeldFrames    int  // How long L has been held
	lUsedModifier  bool // True if A or B was pressed while L held
	lTapTriggered  bool // True for one frame when L tap detected
}

func (s *State) Update() {
	// Store previous state
	s.prevUp, s.prevDown = s.Up, s.Down
	s.prevLeft, s.prevRight = s.Left, s.Right
	s.prevA, s.prevB = s.A, s.B
	s.prevL, s.prevR = s.L, s.R
	s.prevSelect = s.Select

	// Clear one-frame flags
	s.lTapTriggered = false

	// Read current state
	s.Up = p8.Btn(2)    // Up arrow
	s.Down = p8.Btn(3)  // Down arrow
	s.Left = p8.Btn(0)  // Left arrow
	s.Right = p8.Btn(1) // Right arrow
	s.A = p8.Btn(4)     // Z key
	s.B = p8.Btn(5)     // X key

	// L/R need direct Ebiten check (pigo8 doesn't map these to keyboard)
	s.L = ebiten.IsKeyPressed(ebiten.KeyA)
	s.R = ebiten.IsKeyPressed(ebiten.KeyS)

	// Select (Start/Enter handled by pigo8 system menu)
	s.Select = ebiten.IsKeyPressed(ebiten.KeyTab)

	// L tap detection: tap = released quickly without using A/B as modifier
	if s.L {
		s.lHeldFrames++
		if s.APressed() || s.BPressed() {
			s.lUsedModifier = true
		}
	} else if s.prevL {
		// L just released - check if it was a tap
		if s.lHeldFrames < 15 && !s.lUsedModifier {
			s.lTapTriggered = true
		}
		s.lHeldFrames = 0
		s.lUsedModifier = false
	}
}

// Pressed returns true on the frame the button was pressed
func (s *State) APressed() bool  { return s.A && !s.prevA }
func (s *State) BPressed() bool  { return s.B && !s.prevB }
func (s *State) LPressed() bool  { return s.L && !s.prevL }
func (s *State) RPressed() bool  { return s.R && !s.prevR }

// Held returns true while button is held
func (s *State) AHeld() bool { return s.A }
func (s *State) BHeld() bool { return s.B }
func (s *State) LHeld() bool { return s.L }
func (s *State) RHeld() bool { return s.R }

func (s *State) SelectPressed() bool  { return s.Select && !s.prevSelect }
func (s *State) SelectReleased() bool { return !s.Select && s.prevSelect }

// LTapped returns true when L was tapped (quick press+release without A/B modifier)
func (s *State) LTapped() bool { return s.lTapTriggered }
