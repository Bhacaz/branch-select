package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sahilm/fuzzy"
)

// Branch represents a git branch with metadata
type Branch struct {
	Name         string
	RelativeDate string
	Subject      string
	CommitDate   time.Time
	IsCurrent    bool
}

// Model represents the state of the TUI application
type model struct {
	branches       []Branch
	filteredItems  []Branch
	matchedIndices [][]int // Store match positions for each filtered item
	cursor         int
	searchInput    string
	width          int
	height         int
	previewLines   []string
	err            error
	currentBranch  string
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#99ccff")).
			Padding(0, 1)

	borderStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#6699cc")).
			Padding(1, 2)

	selectedItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#ffffff")).
				Background(lipgloss.Color("#555555")).
				Bold(true)

	normalItemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#cccccc"))

	currentBranchStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#99ff99")).
				Bold(true)

	inputStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#99ccff"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888")).
			Italic(true)

	previewStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#aaaaaa")).
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#6699cc")).
			Padding(0, 1)

	// Highlight style for matching characters
	matchHighlightStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#ff6b6b")).
				Bold(true)
)

// getBranches fetches git branches sorted by commit date
func getBranches() ([]Branch, string, error) {
	// Get current branch
	cmd := exec.Command("git", "branch", "--show-current")
	output, err := cmd.Output()
	if err != nil {
		return nil, "", fmt.Errorf("failed to get current branch: %w", err)
	}
	currentBranch := strings.TrimSpace(string(output))

	// Get branches with metadata
	cmd = exec.Command("git", "for-each-ref",
		"--sort=-committerdate",
		"--format=%(refname:short)|%(committerdate:relative)|%(subject)|%(committerdate:iso8601)",
		"refs/heads/")
	output, err = cmd.Output()
	if err != nil {
		return nil, "", fmt.Errorf("failed to get branches: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	branches := make([]Branch, 0, len(lines))

	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) < 4 {
			continue
		}

		commitDate, _ := time.Parse("2006-01-02 15:04:05 -0700", parts[3])

		branch := Branch{
			Name:         parts[0],
			RelativeDate: parts[1],
			Subject:      parts[2],
			CommitDate:   commitDate,
			IsCurrent:    parts[0] == currentBranch,
		}
		branches = append(branches, branch)
	}

	return branches, currentBranch, nil
}

// getGitLog fetches git log preview for a branch
func getGitLog(branchName string) []string {
	cmd := exec.Command("git", "log", "--oneline", "--graph", "--color=never", "-15", branchName)
	output, err := cmd.Output()
	if err != nil {
		return []string{"Failed to get git log"}
	}
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	return lines
}

// checkoutBranch checks out the specified branch
func checkoutBranch(branchName string) error {
	cmd := exec.Command("git", "checkout", branchName)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func initialModel() (model, error) {
	branches, currentBranch, err := getBranches()
	if err != nil {
		return model{}, err
	}

	m := model{
		branches:      branches,
		filteredItems: branches,
		cursor:        0,
		searchInput:   "",
		currentBranch: currentBranch,
	}

	// Load initial preview
	if len(branches) > 0 {
		m.previewLines = getGitLog(branches[0].Name)
	}

	return m, nil
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit

		case "enter":
			if len(m.filteredItems) > 0 && m.cursor < len(m.filteredItems) {
				selectedBranch := m.filteredItems[m.cursor]

				// Don't checkout if already on the branch
				if selectedBranch.Name == m.currentBranch {
					fmt.Printf("Already on branch '%s'\n", selectedBranch.Name)
					return m, tea.Quit
				}

				// Quit the TUI first
				return m, tea.Sequence(
					tea.Quit,
					func() tea.Msg {
						fmt.Printf("Checking out branch: %s\n", selectedBranch.Name)
						err := checkoutBranch(selectedBranch.Name)
						if err != nil {
							fmt.Printf("Error: %v\n", err)
						}
						return nil
					},
				)
			}

		case "up":
			if m.cursor > 0 {
				m.cursor--
				if m.cursor < len(m.filteredItems) {
					m.previewLines = getGitLog(m.filteredItems[m.cursor].Name)
				}
			}

		case "down":
			if m.cursor < len(m.filteredItems)-1 {
				m.cursor++
				if m.cursor < len(m.filteredItems) {
					m.previewLines = getGitLog(m.filteredItems[m.cursor].Name)
				}
			}

		case "backspace":
			if len(m.searchInput) > 0 {
				m.searchInput = m.searchInput[:len(m.searchInput)-1]
				m.filterBranches()
			}

		default:
			// Add character to search input
			if len(msg.String()) == 1 {
				m.searchInput += msg.String()
				m.filterBranches()
			}
		}
	}

	return m, nil
}

func (m *model) filterBranches() {
	if m.searchInput == "" {
		m.filteredItems = m.branches
		m.matchedIndices = nil
		m.cursor = 0
		if len(m.branches) > 0 {
			m.previewLines = getGitLog(m.branches[0].Name)
		}
		return
	}

	// Create a list of branch names for fuzzy matching
	names := make([]string, len(m.branches))
	for i, b := range m.branches {
		names[i] = b.Name
	}

	matches := fuzzy.Find(m.searchInput, names)

	// Create a map of matching indices for quick lookup
	matchMap := make(map[int][]int) // branch index -> matched character indices
	for _, match := range matches {
		matchMap[match.Index] = match.MatchedIndexes
	}

	// Keep branches in original order (sorted by commit time), only filter
	m.filteredItems = make([]Branch, 0)
	m.matchedIndices = make([][]int, 0)

	for i, branch := range m.branches {
		if matchIndices, exists := matchMap[i]; exists {
			m.filteredItems = append(m.filteredItems, branch)
			m.matchedIndices = append(m.matchedIndices, matchIndices)
		}
	}

	// Reset cursor
	if m.cursor >= len(m.filteredItems) {
		m.cursor = 0
	}

	// Update preview
	if len(m.filteredItems) > 0 && m.cursor < len(m.filteredItems) {
		m.previewLines = getGitLog(m.filteredItems[m.cursor].Name)
	} else {
		m.previewLines = []string{}
	}
}

// highlightMatches highlights the matched characters in a string
func highlightMatches(text string, matchIndices []int, baseStyle lipgloss.Style) string {
	if len(matchIndices) == 0 {
		return baseStyle.Render(text)
	}

	var result strings.Builder
	matchMap := make(map[int]bool)
	for _, idx := range matchIndices {
		matchMap[idx] = true
	}

	for i, char := range text {
		if matchMap[i] {
			// Create highlight style that inherits background from baseStyle
			highlightStyle := lipgloss.NewStyle().
				Foreground(lipgloss.Color("#ff6b6b")).
				Bold(true)

			// Copy background from base style
			bg := baseStyle.GetBackground()
			highlightStyle = highlightStyle.Background(bg)

			result.WriteString(highlightStyle.Render(string(char)))
		} else {
			result.WriteString(baseStyle.Render(string(char)))
		}
	}
	return result.String()
}

func (m model) View() string {
	if m.err != nil {
		return fmt.Sprintf("Error: %v\n", m.err)
	}

	// Title
	title := titleStyle.Render("Git Branch Select")

	// Search input
	searchPrompt := inputStyle.Render(fmt.Sprintf(" Search: %s", m.searchInput))
	if m.searchInput == "" {
		searchPrompt = inputStyle.Render(" Search: ")
	}

	// Branch list
	var branchList strings.Builder
	maxItems := 15
	if m.height > 0 {
		maxItems = (m.height - 10) // Adjust based on available height
		if maxItems < 5 {
			maxItems = 5
		}
	}

	start := 0
	end := len(m.filteredItems)

	// Scroll the view to keep cursor visible
	if len(m.filteredItems) > maxItems {
		if m.cursor >= maxItems/2 {
			start = m.cursor - maxItems/2
		}
		end = start + maxItems
		if end > len(m.filteredItems) {
			end = len(m.filteredItems)
			start = end - maxItems
			if start < 0 {
				start = 0
			}
		}
	}

	for i := start; i < end && i < len(m.filteredItems); i++ {
		branch := m.filteredItems[i]
		prefix := "  "
		if branch.IsCurrent {
			prefix = "* "
		}

		// Get match indices for highlighting
		var matchIndices []int
		if m.matchedIndices != nil && i < len(m.matchedIndices) {
			matchIndices = m.matchedIndices[i]
		}

		// Determine the style for this item
		var baseStyle lipgloss.Style
		if i == m.cursor {
			baseStyle = selectedItemStyle
		} else if branch.IsCurrent {
			baseStyle = currentBranchStyle
		} else {
			baseStyle = normalItemStyle
		}

		// Highlight the branch name with matched characters
		highlightedName := highlightMatches(branch.Name, matchIndices, baseStyle)

		// Pad the branch name to maintain alignment
		// Calculate visual width (we need to account for ANSI codes)
		padding := 40 - len(branch.Name)
		if padding < 0 {
			padding = 0
		}

		line := fmt.Sprintf("%s%s%s (%s)",
			baseStyle.Render(prefix),
			highlightedName,
			baseStyle.Render(strings.Repeat(" ", padding)),
			baseStyle.Render(branch.RelativeDate))

		branchList.WriteString(line + "\n")
	}

	// Preview section
	preview := strings.Builder{}
	preview.WriteString(titleStyle.Render("Preview") + "\n\n")
	for _, line := range m.previewLines {
		preview.WriteString(line + "\n")
	}

	// Help text
	help := helpStyle.Render("↑↓: navigate • Enter: checkout • Type to search • Esc: cancel")

	// Layout: split into left (branches) and right (preview)
	leftPanel := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		searchPrompt,
		"",
		branchList.String(),
		"",
		help,
	)

	// Determine widths - more responsive based on terminal size
	leftWidth := 60
	rightWidth := 50
	previewHeight := 25

	if m.width > 0 {
		totalWidth := m.width - 10

		// Adjust ratios based on terminal width
		if m.width > 160 {
			// Wide screen: cap preview at 40%
			leftWidth = totalWidth * 60 / 100
			rightWidth = totalWidth * 40 / 100
		} else if m.width > 120 {
			// Medium-wide: balanced
			leftWidth = totalWidth * 60 / 100
			rightWidth = totalWidth * 40 / 100
		} else {
			// Narrow or default: smaller preview
			leftWidth = totalWidth * 65 / 100
			rightWidth = totalWidth * 35 / 100
		}
	}

	// Set preview height based on terminal height
	if m.height > 0 {
		// Use most of the available height for preview
		previewHeight = m.height - 10
		if previewHeight < 15 {
			previewHeight = 15
		}
		if previewHeight > 40 {
			previewHeight = 40
		}
	}

	leftPanel = lipgloss.NewStyle().Width(leftWidth).Render(leftPanel)

	// Apply width and height to preview, then apply preview style
	rightPanel := previewStyle.Width(rightWidth).Height(previewHeight).Render(preview.String())

	mainContent := lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, "  ", rightPanel)

	return borderStyle.Render(mainContent)
}

func main() {
	// Check if we're in a git repository
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	if err := cmd.Run(); err != nil {
		fmt.Println("Error: Not a git repository")
		os.Exit(1)
	}

	m, err := initialModel()
	if err != nil {
		fmt.Printf("Error initializing: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}
