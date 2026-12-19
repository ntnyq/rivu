package app

import (
	"fmt"
	"math"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/locales"
)

type bandwidthInput struct {
	value string
	unit  int64
}

func bandwidthValue(bytes int64) bandwidthInput {
	unit := int64(1000)
	if bytes >= 1000000 && bytes%1000000 == 0 {
		unit = 1000000
	}
	return bandwidthInput{strconv.FormatFloat(float64(bytes)/float64(unit), 'f', -1, 64), unit}
}
func parseScaled(text string, scale int64) (int64, error) {
	v, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v*float64(scale) >= float64(math.MaxInt64) {
		return 0, fmt.Errorf("invalid numeric value %q", text)
	}
	return int64(math.Round(v * float64(scale))), nil
}
func (v bandwidthInput) bytes() (int64, error) { return parseScaled(v.value, v.unit) }
func clockMinute(value string) (int, error) {
	t, err := time.Parse("15:04", value)
	return t.Hour()*60 + t.Minute(), err
}

func (w *settingsWindow) bandwidthField(label string, value *bandwidthInput, line bool) {
	row := ui.Row().Style(s.Padding(12, 0), s.Gap(8))
	if line {
		row.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	}
	row.Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.Grow(1))
		step, smallest := "1.000", "0.001"
		if value.unit == 1000000 {
			step, smallest = "0.100000", "0.000001"
		}
		minimum := "0"
		if value == &w.slowDownload || value == &w.slowUpload {
			minimum = smallest
		}
		ui.DecimalInput(draftSignal(&value.value), minimum, "", step).Label(label).Style(s.FontSize(11))
		unit := "KB/s"
		if value.unit == 1000000 {
			unit = "MB/s"
		}
		menuControl(label+" "+locales.SettingsBandwidthUnit(), unit).Style(s.Width(75)).Menu(func(m *ui.Menu) {
			for _, choice := range []struct {
				label string
				scale int64
			}{{"KB/s", 1000}, {"MB/s", 1000000}} {
				m.Item(choice.label).Checked(value.unit == choice.scale).OnClick(func() {
					if bytes, err := value.bytes(); err == nil {
						value.value = strconv.FormatFloat(float64(bytes)/float64(choice.scale), 'f', -1, 64)
					}
					value.unit = choice.scale
					w.refresh()
				})
			}
		})
	})
}
func (w *settingsWindow) seedingControl(mode *int) {
	labels := []string{locales.SeedingStopOnCompletion(), locales.SeedingUntilRatio(), locales.SeedingForever()}
	ui.Row().Style(s.Padding(12, 0)).Children(func() {
		ui.Text(locales.SettingsSeedingPolicy()).Style(s.FontSize(12))
		ui.Spacer()
		menuControl(locales.SettingsSeedingPolicy(), labels[*mode]).Style(s.Width(145)).Menu(func(m *ui.Menu) {
			for i, label := range labels {
				m.Item(label).Checked(*mode == i).OnClick(func() {
					*mode = i
					w.refresh()
				})
			}
		})
	})
}
func (w *settingsWindow) automationView() {
	settingGroup(func() {
		w.switchRow(locales.SettingsSchedule(), locales.SettingsScheduleHint(), &w.settings.ScheduleEnabled, false, true)
		timeField(locales.SettingsScheduleStart(), &w.scheduleStart)
		timeField(locales.SettingsScheduleEnd(), &w.scheduleEnd)
	})
	settingGroup(func() {
		w.switchRow(locales.SettingsWatchFolder(), locales.SettingsWatchFolderHint(), &w.settings.WatchEnabled, false, true)
		settingField(locales.SettingsWatchFolderPath(), &w.settings.WatchFolder, true)
		settingField(locales.SettingsWatchTag(), &w.settings.WatchTag, true)
	})
	ui.Text(locales.SettingsAutomationHint()).Style(s.FontSize(11))
}

func timeField(label string, draft *string) {
	// Use a date in UTC so a local DST transition cannot change a wall time.
	initial, _ := time.Parse("15:04", *draft)
	tm := ui.NewSignal(initial)
	ui.Watch(tm.Get, func(v, _ time.Time) { *draft = v.Format("15:04") })
	settingControl(label, true, func() { ui.TimeInput(tm).Label(label) })
}
