package ui

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
)

// traffic ranks the session's bandwidth by process and by destination, so a
// user can see which app is eating the link without opening the raw
// connection table.
func (u *UI) traffic(c *ui.Context) {
	t := c.Theme()
	a := u.A
	group := groupTone(c, groupTraffic)
	up, down := a.TrafficTotals()
	total := up + down

	ui.Column(c).Fill().Gap(10).Children(func() {
		ui.Row(c).FillWidth().Gap(10).Children(func() {
			statTile(c, iconDownload, "本次下载", formatBytes(down), "", colorDown(c))
			statTile(c, iconUpload, "本次上传", formatBytes(up), "", colorUp(c))
			statTile(c, iconSignal, "合计", formatBytes(total), "", group.Base)
			statTile(c, iconGlobe, "域名", fmt.Sprintf("%d", len(a.TrafficHosts)), "", seriesColor(c, 1))
		})

		ui.Row(c).Fill().Grow(1).Gap(10).Children(func() {
			trafficRankCard(c, "应用", iconProcess, "按进程累计", a.TrafficApps, total, func() {
				ui.Spacer(c).Grow(1)
				ui.Text(c, sinceText(a.TrafficSince)).FontSize(11).TextColor(t.TextMuted)
				if actionButton(c, "清空", actTraffic).Width(58).Clicked() {
					a.ResetTraffic()
				}
			})
			trafficRankCard(c, "域名", iconGlobe, "按目标累计", a.TrafficHosts, total, func() {
				ui.Spacer(c).Grow(1)
				ui.Text(c, fmt.Sprintf("Top %d", len(a.TrafficHosts))).FontSize(11).TextColor(t.TextMuted)
			})
		}).Grow(1)
	})
}

func sinceText(start time.Time) string {
	if start.IsZero() {
		return "尚未开始"
	}
	return "始于 " + start.Format("15:04")
}

// trafficRankCard draws one ranking column. The leading rows keep their own
// hue so a glance maps a name to a colour across polls.
func trafficRankCard(c *ui.Context, title string, icon *ui.SVG, hint string, rows []app.TrafficStat, total int64, extra func()) {
	t := c.Theme()
	group := groupTone(c, groupTraffic)

	ui.Column(c).Grow(1).FillHeight().Background(t.Surface).Border(1, t.Border).Radius(10).Padding(12).Gap(8).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Size(20, 20).Radius(5).Background(group.Soft).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Icon(c, icon).FontSize(14).TextColor(group.Base)
			})
			ui.Text(c, title).FontSize(14).Bold()
			ui.Text(c, hint).FontSize(11).TextColor(t.TextMuted)
			extra()
		})
		ui.Divider(c)

		if len(rows) == 0 {
			ui.Column(c).Fill().Center().Gap(6).Children(func() {
				ui.Icon(c, icon).FontSize(24).TextColor(group.Base.Alpha(0.5))
				ui.Text(c, "正在收集流量").FontSize(13).TextColor(t.TextMuted)
			})
			return
		}

		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).FillWidth().Gap(9).Children(func() {
				max := rows[0].Total()
				if max <= 0 {
					max = 1
				}
				for i, s := range rows {
					rankRow(c, i, s, max, total)
				}
			})
		})
	})
}

func rankRow(c *ui.Context, i int, s app.TrafficStat, max, total int64) {
	t := c.Theme()
	col := seriesColor(c, i)
	share := 0.0
	if total > 0 {
		share = float64(s.Total()) * 100 / float64(total)
	}
	ui.Column(c).FillWidth().Gap(4).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Size(16, 16).Radius(4).Background(col.Alpha(0.18)).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, fmt.Sprintf("%d", i+1)).FontSize(11).Bold().TextColor(col)
			})
			ui.Text(c, trim(s.Key, 40)).FontSize(13).TextColor(t.Text).Grow(1).SingleLine()
			ui.Text(c, fmt.Sprintf("%.0f%%", share)).FontSize(11).TextColor(t.TextMuted)
			ui.Text(c, "↓ "+formatBytes(s.Down)).FontSize(11).TextColor(colorDown(c))
			ui.Text(c, "↑ "+formatBytes(s.Up)).FontSize(11).TextColor(colorUp(c))
		})
		progressBar(c, float64(s.Total())/float64(max), tone(col, col.Alpha(0.18), t.Text))
	})
}
