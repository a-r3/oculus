package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/oculus-project/oculus/pkg/kg"
)

// ViewMode represents the current screen/mode
type ViewMode int

const (
	ModeBrowse ViewMode = iota // List all nodes
	ModeDetail                 // Show node details
	ModeBlast                  // Show blast radius
	ModeHelp                   // Help screen
)

// Model represents the TUI application state (Elm Architecture)
type Model struct {
	kg          *kg.KnowledgeGraph
	query       *kg.Query
	viewMode    ViewMode
	selectedIdx int

	nodeList   []kg.Node
	detailNode *kg.Node
	err        error
	width      int
	height     int
}

// NewModel creates a new TUI model
func NewModel(kgraph *kg.KnowledgeGraph) Model {
	query := kg.NewQuery(kgraph)

	// Initial node list (all nodes, sorted by ID)
	nodeList := kgraph.Nodes

	return Model{
		kg:          kgraph,
		query:       query,
		viewMode:    ModeBrowse,
		selectedIdx: 0,
		nodeList:    nodeList,
		width:       80,
		height:      24,
	}
}

// Init initializes the model (Elm Architecture)
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the model (Elm Architecture)
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	}

	return m, nil
}

// handleKeyPress processes keyboard input
func (m Model) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.viewMode {
	case ModeBrowse:
		return m.handleBrowseKeys(msg)
	case ModeDetail:
		return m.handleDetailKeys(msg)
	case ModeBlast:
		return m.handleBlastKeys(msg)
	case ModeHelp:
		return m.handleHelpKeys(msg)
	}
	return m, nil
}

// handleBrowseKeys handles keys in browse mode
func (m Model) handleBrowseKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "up", "k":
		if m.selectedIdx > 0 {
			m.selectedIdx--
		}

	case "down", "j":
		if m.selectedIdx < len(m.nodeList)-1 {
			m.selectedIdx++
		}

	case "enter":
		// View details of selected node
		if m.selectedIdx < len(m.nodeList) {
			m.detailNode = &m.nodeList[m.selectedIdx]
			m.viewMode = ModeDetail
		}

	case "b":
		// Toggle blast radius view
		if m.selectedIdx < len(m.nodeList) {
			m.detailNode = &m.nodeList[m.selectedIdx]
			m.viewMode = ModeBlast
		}

	case "?":
		m.viewMode = ModeHelp
	}

	return m, nil
}

// handleDetailKeys handles keys in detail mode
func (m Model) handleDetailKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "esc":
		m.viewMode = ModeBrowse
		m.detailNode = nil

	case "b":
		m.viewMode = ModeBlast

	case "?":
		m.viewMode = ModeHelp
	}

	return m, nil
}

// handleBlastKeys handles keys in blast mode
func (m Model) handleBlastKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "esc":
		m.viewMode = ModeDetail

	case "?":
		m.viewMode = ModeHelp
	}

	return m, nil
}

// handleHelpKeys handles keys in help mode
func (m Model) handleHelpKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "esc", "?":
		// Return to previous mode (default to browse)
		if m.detailNode != nil {
			m.viewMode = ModeDetail
		} else {
			m.viewMode = ModeBrowse
		}
	}

	return m, nil
}

// View renders the current state (Elm Architecture)
func (m Model) View() string {
	switch m.viewMode {
	case ModeBrowse:
		return m.renderBrowse()
	case ModeDetail:
		return m.renderDetail()
	case ModeBlast:
		return m.renderBlast()
	case ModeHelp:
		return m.renderHelp()
	}
	return "Unknown view mode"
}

// renderBrowse renders the browse/list view
func (m Model) renderBrowse() string {
	s := "📊 Oculus Knowledge Graph Browser\n\n"
	s += fmt.Sprintf("Total nodes: %d\n\n", len(m.nodeList))

	// Show a window of nodes around the selection
	start := m.selectedIdx - 5
	if start < 0 {
		start = 0
	}
	end := start + 15
	if end > len(m.nodeList) {
		end = len(m.nodeList)
	}

	for i := start; i < end; i++ {
		node := m.nodeList[i]
		cursor := "  "
		if i == m.selectedIdx {
			cursor = "→ "
		}
		s += fmt.Sprintf("%s[%s] %s\n", cursor, node.Type, node.ID)
	}

	s += "\n"
	s += "Navigation: ↑/k up, ↓/j down | Enter: details | b: blast radius | ?: help | q: quit\n"

	return s
}

// renderDetail renders the detail view for a node
func (m Model) renderDetail() string {
	if m.detailNode == nil {
		return "No node selected"
	}

	node := m.detailNode
	s := fmt.Sprintf("Node Details: %s\n\n", node.ID)
	s += fmt.Sprintf("Type: %s\n\n", node.Type)

	s += "Properties:\n"
	for key, val := range node.Properties {
		s += fmt.Sprintf("  %s: %v\n", key, val)
	}

	s += "\nEdges:\n"
	edges := m.query.GetEdges(node.ID)
	if len(edges) == 0 {
		s += "  (no edges)\n"
	} else {
		for _, edge := range edges {
			if edge.From == node.ID {
				s += fmt.Sprintf("  → %s [%s]\n", edge.To, edge.Type)
			} else {
				s += fmt.Sprintf("  ← %s [%s]\n", edge.From, edge.Type)
			}
		}
	}

	s += "\n"
	s += "esc: back | b: blast radius | ?: help | q: quit\n"

	return s
}

// renderBlast renders the blast radius view
func (m Model) renderBlast() string {
	if m.detailNode == nil {
		return "No node selected"
	}

	s := fmt.Sprintf("Blast Radius: %s\n\n", m.detailNode.ID)
	s += "(Blast radius computation not yet integrated - coming soon)\n\n"

	s += "esc: back to details | ?: help | q: quit\n"

	return s
}

// renderHelp renders the help screen
func (m Model) renderHelp() string {
	s := "Oculus TUI Help\n\n"
	s += "Browse Mode:\n"
	s += "  ↑/k       - Move up\n"
	s += "  ↓/j       - Move down\n"
	s += "  Enter     - View node details\n"
	s += "  b         - Show blast radius\n"
	s += "  ?         - Show this help\n"
	s += "  q/Ctrl+C  - Quit\n\n"

	s += "Detail Mode:\n"
	s += "  esc       - Back to browse\n"
	s += "  b         - Show blast radius\n"
	s += "  ?         - Show this help\n"
	s += "  q/Ctrl+C  - Quit\n\n"

	s += "Press esc or ? to return\n"

	return s
}
