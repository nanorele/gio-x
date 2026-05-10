package component_test

import (
	"testing"
	"time"

	materials "github.com/nanorele/gio-x/component"
)

func TestNewNavBasic(t *testing.T) {
	nav := materials.NewNav("title", "subtitle")
	if nav.Title != "title" {
		t.Errorf("expected Title=title, got %q", nav.Title)
	}
	if nav.Subtitle != "subtitle" {
		t.Errorf("expected Subtitle=subtitle, got %q", nav.Subtitle)
	}
	if nav.AlphaPalette.Hover == 0 {
		t.Errorf("expected non-zero default Hover alpha")
	}
	if nav.AlphaPalette.Selected == 0 {
		t.Errorf("expected non-zero default Selected alpha")
	}
}

func TestAddNavItemFirstItemSelected(t *testing.T) {
	nav := materials.NewNav("t", "s")
	nav.AddNavItem(materials.NavItem{Tag: "first", Name: "First"})
	if got := nav.CurrentNavDestination(); got != "first" {
		t.Errorf("expected first added item to be selected, got %v", got)
	}
}

func TestAddNavItemSecondItemNotSelected(t *testing.T) {
	nav := materials.NewNav("t", "s")
	nav.AddNavItem(materials.NavItem{Tag: "first", Name: "First"})
	nav.AddNavItem(materials.NavItem{Tag: "second", Name: "Second"})
	if got := nav.CurrentNavDestination(); got != "first" {
		t.Errorf("expected first item still selected after adding second, got %v", got)
	}
}

func TestSetNavDestinationChangesSelected(t *testing.T) {
	nav := materials.NewNav("t", "s")
	nav.AddNavItem(materials.NavItem{Tag: "a", Name: "A"})
	nav.AddNavItem(materials.NavItem{Tag: "b", Name: "B"})

	nav.SetNavDestination("b")
	if got := nav.CurrentNavDestination(); got != "b" {
		t.Errorf("expected SetNavDestination to switch to b, got %v", got)
	}
	if !nav.NavDestinationChanged() {
		t.Errorf("expected NavDestinationChanged to be true after switch")
	}
}

func TestSetNavDestinationUnknownTagNoChange(t *testing.T) {
	nav := materials.NewNav("t", "s")
	nav.AddNavItem(materials.NavItem{Tag: "a", Name: "A"})
	nav.AddNavItem(materials.NavItem{Tag: "b", Name: "B"})

	nav.SetNavDestination("missing")
	if got := nav.CurrentNavDestination(); got != "a" {
		t.Errorf("expected unchanged selection when tag missing, got %v", got)
	}
}

func TestSetNavDestinationSameTagNoChange(t *testing.T) {
	nav := materials.NewNav("t", "s")
	nav.AddNavItem(materials.NavItem{Tag: "a", Name: "A"})
	nav.AddNavItem(materials.NavItem{Tag: "b", Name: "B"})
	// Use SetNavDestination on already-selected item.
	nav.SetNavDestination("a")
	if nav.NavDestinationChanged() {
		t.Errorf("expected NavDestinationChanged to be false when re-selecting current item")
	}
}

func TestUnselectNavDestination(t *testing.T) {
	nav := materials.NewNav("t", "s")
	nav.AddNavItem(materials.NavItem{Tag: "a", Name: "A"})
	// Should not panic and should not affect CurrentNavDestination tag.
	nav.UnselectNavDestination()
	if got := nav.CurrentNavDestination(); got != "a" {
		t.Errorf("expected current tag unchanged after UnselectNavDestination, got %v", got)
	}
	if nav.NavDestinationChanged() {
		t.Errorf("expected NavDestinationChanged to be reset after UnselectNavDestination")
	}
}

func TestNewModalNavBuildsDrawer(t *testing.T) {
	modal := materials.NewModal()
	mnav := materials.NewModalNav(modal, "title", "subtitle")
	if mnav == nil {
		t.Fatal("NewModalNav returned nil")
	}
	if mnav.NavDrawer == nil {
		t.Errorf("expected ModalNavDrawer.NavDrawer to be non-nil")
	}
	if mnav.NavDrawer.Title != "title" {
		t.Errorf("expected modal nav title=title, got %q", mnav.NavDrawer.Title)
	}
}

func TestModalNavFromExistingDrawer(t *testing.T) {
	nav := materials.NewNav("a", "b")
	modal := materials.NewModal()
	mnav := materials.ModalNavFrom(&nav, modal)
	if mnav.NavDrawer != &nav {
		t.Errorf("expected ModalNavFrom to wrap the provided NavDrawer pointer")
	}
}

func TestModalNavToggleAppearDisappearDoNotPanic(t *testing.T) {
	modal := materials.NewModal()
	mnav := materials.NewModalNav(modal, "t", "s")

	now := time.Now()
	// These all internally call Layout (which mutates Modal.Widget closure)
	// and toggle visibility on the underlying ModalLayer. We only verify
	// they don't panic and don't leave the modal Widget nil.
	mnav.Appear(now)
	if modal.Widget == nil {
		t.Errorf("expected modal.Widget to be set after Appear")
	}
	mnav.ToggleVisibility(now.Add(time.Second))
	mnav.Disappear(now.Add(2 * time.Second))
}
