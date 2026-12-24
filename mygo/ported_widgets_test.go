package tinadecui

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPortedControlsAndInputsRender(t *testing.T) {
	checked := ui.NewSignal(false)
	sw := ui.NewSignal(true)
	radio := ui.NewSignal("zinc")
	slider := ui.NewSignal(42.0)
	num := ui.NewSignal(8.0)
	pin := ui.NewSignal("12")
	tags := ui.NewSignalFunc([]string{"Zinc", "MyGo"}, slices.Equal)
	draft := ui.NewSignal("")

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, TokensFor(ModeDark, AccentZinc))
		ui.Column().Style(style.Of(style.Width(style.Fill), style.Gap(Space(3)))).Children(func() {
			Checkbox(c, checked, "Persist memory")
			Switch(c, sw, "Vapor runtime")
			RadioGroup(c, func() {
				Radio(c, radio, "zinc", "Zinc")
				Radio(c, radio, "island", "Island")
			})
			Slider(c, slider, 0, 100)
			Progress(c, 0.68)
			NumberField(c, num, 0, 99, 1)
			Skeleton(c, 120, 16, RadiusControl)
			KbdGroup(c, "Ctrl", "K")
			InputGroup(c, func() {
				InputGroupAddon(c, IconSearch, "")
				ui.TextInput(draft).Placeholder("Search...")
			})
			ButtonGroup(c, func() {
				ButtonWith(c, "Day", ButtonOptions{Variant: ButtonGhost, Size: SizeSM})
				ButtonWith(c, "Week", ButtonOptions{Variant: ButtonGhost, Size: SizeSM})
			})
			PinInput(c, pin, 4)
			TagsInput(c, tags, "Add tag...")
			Field(c, "Name", "Workspace label", "", func() {
				ui.TextInput(draft)
			})
			Field(c, "Token", "", "Required field", func() {
				ui.TextInput(draft)
			})
		})
	}, 960, 1200)
	defer tt.Close()

	// Exercise interactive NumberField buttons
	tt.Click("Increase")
	if num.Peek() != 9 {
		t.Fatalf("NumberField Increase = %v, want 9", num.Peek())
	}
	tt.Click("Decrease")
	tt.Click("Decrease")
	if num.Peek() != 7 {
		t.Fatalf("NumberField Decrease = %v, want 7", num.Peek())
	}

	// Exercise Checkbox and Switch toggles
	tt.Click("Persist memory")
	if !checked.Peek() {
		t.Fatal("Checkbox did not toggle on")
	}
	tt.Click("Vapor runtime")
	if sw.Peek() {
		t.Fatal("Switch did not toggle off")
	}

	// Exercise Radio selection
	tt.Click("Island")
	if radio.Peek() != "island" {
		t.Fatalf("Radio = %q, want island", radio.Peek())
	}

	// Exercise TagsInput removal
	tt.Click("Remove Zinc")
	if got := tags.Peek(); len(got) != 1 || got[0] != "MyGo" {
		t.Fatalf("TagsInput after remove = %v, want [MyGo]", got)
	}
}

func TestPortedOverlaysDisclosureAndDisplayRender(t *testing.T) {
	dialogOpen := ui.NewSignal(true)
	alertOpen := ui.NewSignal(false)
	drawerOpen := ui.NewSignal(false)
	popOpen := ui.NewSignal(false)
	accOpen := ui.NewSignal(true)
	colOpen := ui.NewSignal(false)
	traceOpen := ui.NewSignal(true)
	page := 1
	crumb := -1
	confirmed := false
	copied := false

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, TokensFor(ModeLight, AccentZinc))
		ToastViewport(c)
		ui.Column().Style(style.Of(style.Width(style.Fill), style.Gap(Space(3)))).Children(func() {
			anchor := Button(c, "More", ButtonOutline, func() { popOpen.Set(true) })
			Tooltip(c, anchor, "Open actions")
			Popover(c, anchor, popOpen, func() {
				ui.Text("Popover content")
			})
			ToastCard(c, "Saved", "Monochrome Zinc toast", ToastSuccess, func() {})
			Alert(c, "Notice", "System running normally", ToneInfo)
			Accordion(c, func() {
				AccordionItem(c, "Section 1", accOpen, func() {
					ui.Text("Accordion body")
				})
			})
			Collapsible(c, "Details", colOpen, func() {
				ui.Text("Collapsible body")
			})
			Stepper(c, 1, []StepperStep{
				{Title: "Audit", Description: "Done"},
				{Title: "Port", Description: "Active"},
				{Title: "Verify", Description: "Next"},
			})
			Breadcrumb(c, []string{"Home", "TinadecUI", "MyGo"}, func(i int) { crumb = i })
			Pagination(c, page, 3, func(p int) { page = p })
			Item(c, ItemOptions{
				Icon:        IconLayers,
				Title:       "Tokens",
				Description: "Monochrome Zinc",
				Outlined:    true,
			})
			DataTable(c,
				[]DataTableColumn{{Label: "Task"}, {Label: "Status", Width: 100}},
				[][]string{{"Sync MyGo", "Done"}, {"Verify Build", "Running"}},
			)
			AvatarGroup(c, []string{"Ada", "Lin", "Eve", "Kai"}, 28, 3)
			CodeBlock(c, "example.go", "tokens := tinadecui.LightTokens()", func() { copied = true })
			Trace(c, traceOpen, "Analyzed packages", []TraceStep{
				{Text: "All widgets wired", Tone: ToneSuccess},
				{Text: "Zero CGO required", Tone: ToneNeutral},
			})
			Marker(c, "Today")
			Bubble(c, BubbleEnd, "", "Looks clean!", "11:48")
			Bubble(c, BubbleStart, "Tinadec", "Ready to ship.", "")

			Dialog(c, dialogOpen, DialogOptions{Title: "Edit", Description: "Modal body", ShowClose: true}, func() {
				ui.Text("Dialog content")
			})
			AlertDialog(c, alertOpen, AlertDialogOptions{
				Title:        "Delete item",
				Description:  "Cannot undo",
				Destructive:  true,
				ConfirmLabel: "Delete",
				OnConfirm:    func() { confirmed = true },
			})
			Drawer(c, drawerOpen, DrawerOptions{Side: DrawerRight, Title: "Inspector"}, func() {
				ui.Text("Drawer body")
			})
		})
	}, 1024, 1400)
	defer tt.Close()

	// Confirm dialog close works
	tt.Click("Close")
	if dialogOpen.Peek() {
		t.Fatal("Dialog close button did not close dialog")
	}

	// Confirm AlertDialog confirm callback
	alertOpen.Set(true)
	tt.Advance(20 * time.Millisecond)
	if err := tt.Click("Delete"); err != nil {
		t.Fatalf("Click(Delete) failed: %v", err)
	}
	if !confirmed || alertOpen.Peek() {
		t.Fatalf("AlertDialog confirm failed: confirmed=%v open=%v", confirmed, alertOpen.Peek())
	}

	// Confirm Pagination and Breadcrumb callbacks
	tt.Click("Page 2")
	if page != 2 {
		t.Fatalf("Pagination page = %d, want 2", page)
	}
	tt.Click("Home")
	if crumb != 0 {
		t.Fatalf("Breadcrumb crumb = %d, want 0", crumb)
	}

	// Confirm CodeBlock copy callback
	tt.Click("Copy code")
	if !copied {
		t.Fatal("CodeBlock copy button did not invoke callback")
	}
}

func TestPortedAdvancedWidgetsRender(t *testing.T) {
	ctxOpen := ui.NewSignal(false)
	comboText := ui.NewSignal("")
	cmdQuery := ui.NewSignal("")
	selected := ui.NewSignal("Monochrome Zinc")
	dateRange := ui.NewSignal(ui.DateRange{})
	ran := false

	tt := ui.NewTester(func() {
		c := ui.Current()
		ApplyTheme(c, TokensFor(ModeDark, AccentZinc))
		ui.Column().Style(style.Of(style.Width(style.Fill), style.Gap(Space(3)))).Children(func() {
			target := Button(c, "Target", ButtonOutline, nil)
			ContextMenu(c, target, ctxOpen, []ContextMenuItem{
				{Label: "Rename", Shortcut: "F2", OnSelect: func() {}},
				{Separator: true},
				{Label: "Delete", Destructive: true, OnSelect: func() {}},
			})
			Combobox(c, comboText, []string{"Zinc", "Slate", "Neutral"}, "Pick theme...", nil)
			CommandPalette(c, cmdQuery, []CommandItem{
				{Label: "Toggle Theme", Shortcut: "Ctrl+T", Icon: IconSun, OnRun: func() { ran = true }},
				{Label: "Open Settings", Shortcut: "Ctrl+,", Icon: IconSettings, OnRun: func() {}},
			}, "Run command...")
			RangeCalendar(c, dateRange)
			Select(c, selected, []string{"Monochrome Zinc", "Island", "Immersive"})
			AspectBox(c, 320, 16.0/9.0, func() {
				ui.Text("16:9")
			})
		})
	}, 960, 1000)
	defer tt.Close()

	if err := tt.Click("Toggle Theme"); err != nil {
		t.Fatalf("CommandPalette Click failed: %v", err)
	}
	if !ran {
		t.Fatal("CommandPalette OnRun callback did not fire")
	}
}
