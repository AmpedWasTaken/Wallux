from pathlib import Path
import re

for p in Path("internal/tui").glob("*.go"):
    if p.name.startswith("terminal_v2"):
        continue
    s = p.read_text()
    s = s.replace('"github.com/charmbracelet/bubbletea"', '"charm.land/bubbletea/v2"').replace('"github.com/charmbracelet/lipgloss"', '"charm.land/lipgloss/v2"')
    s = s.replace("tea.KeyMsg", "tea.KeyPressMsg")
    s = re.sub(r'Type:\s*tea.KeyRunes,\s*Runes:\s*\[\]rune\(([^)\n]+)\)', r'Text: \1', s)
    s = re.sub(r'Type:\s*tea.KeyCtrl([A-Z])\b', lambda m:"Code: '"+m[1].lower()+"', Mod: tea.ModCtrl", s)
    s = s.replace("Type: tea.KeyShiftTab", "Code: tea.KeyTab, Mod: tea.ModShift")
    s = s.replace("Type: tea.KeyPgUp", "Code: tea.KeyPgUp").replace("Type: tea.KeyPgDown", "Code: tea.KeyPgDown")
    s = s.replace("Type: tea.Key", "Code: tea.Key")
    s = re.sub(r'(\w+)\.Type == tea.KeyRunes',r'\1.Text != ""',s)
    s = re.sub(r'(\w+)\.Type != tea.KeyRunes',r'\1.Text == ""',s)
    s = re.sub(r'(\w+)\.Type == tea.KeySpace',r'\1.Code == tea.KeySpace',s)
    s = re.sub(r'(\w+)\.Runes\b',r'\1.Text',s)
    s = s.replace('case " ":','case "space":').replace('k == " " ||','k == "space" ||')
    s = s.replace("tea.MouseMsg", "pointerEvent").replace("tea.MouseAction", "pointerAction")
    for old,new in (("Left","Left"),("Right","Right"),("Middle","Middle"),("None","None"),("WheelUp","WheelUp"),("WheelDown","WheelDown"),("WheelLeft","WheelLeft"),("WheelRight","WheelRight")):
        s=s.replace("tea.MouseButton"+old,"tea.Mouse"+new)
    s = s.replace("m.View()", "m.render()")
    if p.name == "layout.go":
        s = s.replace("func (m *app) View() string", "func (m *app) render() string")
    if p.name == "app.go":
        s = s.replace("tea.WithContext(ctx), tea.WithAltScreen(), tea.WithMouseAllMotion(), tea.WithReportFocus()", "tea.WithContext(ctx)")
        s = s.replace("case pointerEvent:\n\t\tm.mouse(v)", "case tea.MouseMsg:\n\t\tm.mouse(normalizePointer(v))\n\tcase tea.PasteMsg:\n\t\tm.paste(v.Content)")
        s = s.replace('case "f6":', '''case "y":
        if m.plainTable() && s.tab==1 {
            rows:=s.visibleRules()
            if s.selected>=0&&s.selected<len(rows) {
                m.draftNotice="Copy requested · terminal OSC 52 support required"
                return tea.SetClipboard(safe(rows[s.selected].Raw))
            }
        }
    case "f6":''')
    if p.name == "theme.go":
        s = s.replace('"strings"', '"strings"\n"charm.land/lipgloss/v2/compat"')
        s = re.sub(r'lipgloss.AdaptiveColor\{Light: ("[^"]+"), Dark: ("[^"]+")\}',r'compat.AdaptiveColor{Light: lipgloss.Color(\1), Dark: lipgloss.Color(\2)}',s)
        s = s.replace('{name: "transparent"},', '''{name: "transparent"},
    {name:"light", background:"#fafafa",text:"#242424",primary:"#101010",secondary:"#555555",muted:"#737373",border:"#959595",surface:"#e5e5e5",accent:"#0055aa",success:"#08752e",warning:"#925000",error:"#b00020"},''')
    if p.name == "readme_capture_test.go":
        s=s.replace('\n\t"github.com/muesli/termenv"', '').replace('\n\tlipgloss.SetColorProfile(termenv.TrueColor)', '')
    if p.name == "layout.go":
        s=s.replace('Space Mark  Ctrl+U Clear marks','Space Mark  Ctrl+U Clear marks  y Copy raw')
    p.write_text(s)

for p in Path(".github/workflows").glob("*.yml"):
    if p.name != "format-once.yml":
        p.write_text(p.read_text().replace("1.23.x","1.26.x"))
p=Path("README.md")
s=p.read_text().replace("1.23%2B","1.26%2B").replace("Go 1.23+", "Go 1.26+").replace("Mono and Transparent", "Mono, Transparent and Light")
p.write_text(s)
