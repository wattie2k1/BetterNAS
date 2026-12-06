package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// col wählt die ANSI-Farbnummer auf der Linux-Konsole (dort per ApplyConsolePalette umbelegt),
// sonst den Hexwert – so sieht der Installer überall nach BetterNAS aus.
func col(ansi, hex string) lipgloss.Color {
	if onLinuxConsole() {
		return lipgloss.Color(ansi)
	}
	return lipgloss.Color(hex)
}

var (
	accent    = col("4", "#6366F1")  // Indigo
	accentAlt = col("12", "#2B3270") // dunkles Indigo für Rahmen und Flächen
	cyanCol   = col("6", "#22D3EE")
	pinkCol   = col("5", "#E879F9")
	textCol   = col("15", "#F1F4FF")
	mutedCol  = col("8", "#8791BD")
	okCol     = col("2", "#34D399")
	errCol    = col("1", "#F87171")
	warnCol   = col("3", "#FBBF24")

	logoStyle   = lipgloss.NewStyle().Bold(true).Foreground(textCol).Background(pinkCol)
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(textCol)
	stepStyle   = lipgloss.NewStyle().Bold(true).Foreground(cyanCol)
	labelStyle  = lipgloss.NewStyle().Width(34).Foreground(mutedCol)
	focusStyle  = lipgloss.NewStyle().Foreground(cyanCol).Bold(true)
	dimStyle    = lipgloss.NewStyle().Foreground(mutedCol)
	errStyle    = lipgloss.NewStyle().Foreground(errCol).Bold(true)
	warnStyle   = lipgloss.NewStyle().Foreground(warnCol)
	selStyle    = lipgloss.NewStyle().Bold(true).Foreground(textCol).Background(accent)
	keyStyle    = lipgloss.NewStyle().Bold(true).Foreground(textCol).Background(accentAlt).Padding(0, 1)
	cardStyle   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(accent).Padding(1, 3)
	buttonStyle = lipgloss.NewStyle().Padding(0, 3).Border(lipgloss.RoundedBorder()).BorderForeground(accentAlt)
	activeBtn   = lipgloss.NewStyle().Padding(0, 3).Border(lipgloss.RoundedBorder()).BorderForeground(accent).Foreground(textCol).Background(accent).Bold(true)
)

// progressBar zeichnet den Installationsfortschritt mit dem Farbverlauf des Boot-Menüs
// (Indigo → Cyan → Magenta); mit 16 Farben ist er in drei Abschnitte gestuft.
func progressBar(width, percent int) string {
	if width < 10 {
		width = 10
	}
	filled := width * percent / 100
	colors := []lipgloss.Color{accent, cyanCol, pinkCol}
	var b strings.Builder
	for i := 0; i < width; i++ {
		if i < filled {
			b.WriteString(lipgloss.NewStyle().Foreground(colors[i*3/width]).Render("█"))
		} else {
			b.WriteString(lipgloss.NewStyle().Foreground(accentAlt).Render("█"))
		}
	}
	return b.String() + " " + titleStyle.Render(fmt.Sprintf("%d %%", percent))
}

var stepKeys = map[Step]string{
	StepLanguage: "step.language", StepKeymap: "step.keymap", StepTimezone: "step.timezone",
	StepDisk: "step.disk", StepLayout: "step.layout", StepHostname: "step.hostname",
	StepNetwork: "step.network", StepAdmin: "step.admin", StepSummary: "step.summary",
	StepInstalling: "step.install", StepDone: "step.done", StepFailed: "step.failed",
}

const cardWidth = 78

func (m Model) innerWidth() int {
	w := cardWidth
	if m.width > 0 && m.width-4 < w {
		w = m.width - 4
	}
	if w < 40 {
		w = 40
	}
	return w - 8 // Rahmen und Innenabstand
}

// stepDots zeigt den Fortschritt durch die neun Schritte.
func (m Model) stepDots() string {
	var parts []string
	for i := 0; i <= int(StepSummary); i++ {
		switch {
		case i < int(m.step):
			parts = append(parts, lipgloss.NewStyle().Foreground(accent).Render("●"))
		case i == int(m.step):
			parts = append(parts, focusStyle.Render("◉"))
		default:
			parts = append(parts, dimStyle.Render("○"))
		}
	}
	return strings.Join(parts, " ")
}

func (m Model) footer() string {
	var parts []string
	for _, p := range strings.Split(m.t("help"), " · ") {
		k, d, ok := strings.Cut(p, ": ")
		if !ok {
			parts = append(parts, dimStyle.Render(p))
			continue
		}
		parts = append(parts, keyStyle.Render(k)+" "+dimStyle.Render(d))
	}
	return strings.Join(parts, " ")
}

func (m Model) View() string {
	var b strings.Builder
	head := m.t(stepKeys[m.step])
	b.WriteString(logoStyle.Render(" ≡ ") + " " + titleStyle.Render("BetterNAS") + "  " + dimStyle.Render(strings.TrimPrefix(m.t("title"), "BetterNAS ")) + "\n")
	if m.step <= StepSummary {
		b.WriteString(m.stepDots() + "  " + dimStyle.Render(fmt.Sprintf("%d/9", int(m.step)+1)) + "\n")
	} else {
		b.WriteString("\n")
	}
	b.WriteString("\n" + titleStyle.Render(head) + "\n" + dimStyle.Render(strings.Repeat("─", m.innerWidth())) + "\n\n")

	switch m.step {
	case StepSummary:
		b.WriteString(m.summaryView())
	case StepInstalling:
		b.WriteString(progressBar(m.innerWidth()-8, m.progress.percent) + "\n\n" + dimStyle.Render(m.progress.step) + "\n")
	case StepDone:
		b.WriteString(lipgloss.NewStyle().Foreground(okCol).Bold(true).Render("✓ ") + fmt.Sprintf(m.t("done.text"), m.answers.Hostname) + "\n")
	case StepFailed:
		msg := ""
		if m.result != nil {
			msg = m.result.Error()
		}
		b.WriteString(errStyle.Render("✗ "+msg) + "\n\n" + fmt.Sprintf(m.t("failed.text"), m.deps.LogPath) + "\n")
	default:
		b.WriteString(m.formView())
	}

	if m.errText != "" {
		b.WriteString("\n" + errStyle.Render("! "+m.errText) + "\n")
	}
	card := cardStyle.Width(m.innerWidth() + 6).Render(strings.TrimRight(b.String(), "\n"))
	out := card
	if m.step <= StepSummary {
		out = lipgloss.JoinVertical(lipgloss.Center, card, m.footer())
	}
	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, out)
	}
	return out + "\n"
}

func (m Model) formView() string {
	var b strings.Builder
	switch m.step {
	case StepDisk:
		if len(m.deps.Targets) == 0 {
			return errStyle.Render(m.t("disk.none")) + "\n"
		}
		b.WriteString(dimStyle.Render(m.t("disk.hint")) + "\n\n")
	case StepAdmin:
		b.WriteString(dimStyle.Render(m.t("admin.hint")) + "\n\n")
	}
	vis := m.visible()
	fs := m.fields[m.step]
	if len(vis) == 1 && fs[vis[0]].kind == kindChoice {
		f := fs[vis[0]]
		for i, o := range f.options {
			note := ""
			if m.step == StepDisk {
				note = m.targetNotes(i)
			}
			if i == f.idx {
				b.WriteString(selStyle.Render(" ▸ "+o+" ") + note + "\n")
			} else {
				b.WriteString("   " + o + " " + note + "\n")
			}
		}
		return b.String()
	}
	for pos, i := range vis {
		f := fs[i]
		label := labelStyle.Render(m.t(f.key))
		var val string
		switch f.kind {
		case kindInput:
			val = f.input.View()
		case kindChoice:
			opt := ""
			if len(f.options) > 0 {
				opt = f.options[f.idx]
				if f.key == "net.mode" {
					opt = map[string]string{"dhcp": m.t("net.dhcp"), "static": m.t("net.static")}[f.values[f.idx]]
				}
			}
			val = focusStyle.Render("◀ ") + opt + focusStyle.Render(" ▶")
		case kindToggle:
			box := dimStyle.Render("▢")
			if f.on {
				box = lipgloss.NewStyle().Foreground(okCol).Bold(true).Render("▣")
			}
			val = box
		}
		if pos == m.focus {
			label = focusStyle.Width(34).Render("▸ " + m.t(f.key))
		}
		b.WriteString(label + " " + val + "\n")
	}
	return b.String()
}

func (m Model) targetNotes(i int) string {
	t := m.deps.Targets[i]
	var notes []string
	if t.HasData {
		notes = append(notes, m.t("disk.hasdata"))
	}
	if t.Warning != "" {
		notes = append(notes, t.Warning)
	}
	if len(notes) == 0 {
		return ""
	}
	return "  " + warnStyle.Render("("+strings.Join(notes, "; ")+")")
}

func (m Model) summaryView() string {
	a := m.answers
	t := m.target()
	var b strings.Builder
	row := func(k, v string) { b.WriteString(labelStyle.Render(m.t(k)) + " " + titleStyle.Render(v) + "\n") }
	row("sum.disk", describeTarget(t))
	parts := "EFI 512 MiB, System "
	if a.CreateAppdata && t.SizeBytes>>30 >= uint64(a.RootSizeGiB)+9 {
		parts += fmt.Sprintf("%d GiB, /srv/appdata: Rest", a.RootSizeGiB)
	} else {
		parts += "gesamte Platte"
	}
	row("sum.parts", parts)
	row("sum.host", a.Hostname+" ("+a.Hostname+".local)")
	if a.Net.DHCP {
		row("sum.net", a.Net.Interface+", "+m.t("net.dhcp"))
	} else {
		row("sum.net", fmt.Sprintf("%s, %s, GW %s, DNS %s", a.Net.Interface, a.Net.Address, a.Net.Gateway, strings.Join(a.Net.DNS, ", ")))
	}
	row("sum.user", a.AdminUser)
	b.WriteString("\n")
	if t.HasData {
		b.WriteString(errStyle.Render(fmt.Sprintf(m.t("sum.wipe"), nonEmpty(t.Model, t.Device), humanSize(t.SizeBytes))) + "\n\n")
	}
	back, inst := buttonStyle, buttonStyle
	if m.sumIdx == 0 {
		back = activeBtn
	} else {
		inst = activeBtn
	}
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, back.Render(m.t("sum.back")), "  ", inst.Render(m.t("sum.install"))) + "\n")
	return b.String()
}
