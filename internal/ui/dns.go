package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/settings"
)

func (u *UI) loadDNS() {
	u.dnsLoaded = true
	d := u.A.Settings.DNS
	u.dnsNameservers = strings.Join(d.Nameservers, "\n")
	u.dnsFallback = strings.Join(d.Fallback, "\n")
	u.dnsDefault = strings.Join(d.DefaultNameservers, "\n")
	u.dnsHosts = hostsText(d.Hosts)
}

func hostsText(hosts map[string]string) string {
	keys := make([]string, 0, len(hosts))
	for k := range hosts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, k := range keys {
		lines = append(lines, k+" "+hosts[k])
	}
	return strings.Join(lines, "\n")
}

func parseLines(s string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, 8)
	for _, line := range strings.FieldsFunc(s, func(r rune) bool {
		return r == '\n' || r == '\r' || r == ',' || r == ';'
	}) {
		line = strings.TrimSpace(line)
		if line == "" || seen[line] {
			continue
		}
		seen[line] = true
		out = append(out, line)
	}
	return out
}

func parseHosts(s string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		out[fields[0]] = strings.Join(fields[1:], " ")
	}
	return out
}

func (u *UI) saveDNS() {
	a := u.A
	d := settings.RecommendedDNS()
	d.Mode = a.Settings.DNS.Mode
	d.IPv6 = a.Settings.DNS.IPv6
	d.Nameservers = parseLines(u.dnsNameservers)
	if len(d.Nameservers) == 0 {
		d.Nameservers = settings.RecommendedDNS().Nameservers
	}
	d.Fallback = parseLines(u.dnsFallback)
	d.DefaultNameservers = parseLines(u.dnsDefault)
	if len(d.DefaultNameservers) == 0 {
		d.DefaultNameservers = settings.RecommendedDNS().DefaultNameservers
	}
	d.Hosts = parseHosts(u.dnsHosts)
	a.Settings.DNS = d
	a.Save()
	a.ApplyDNS()
	a.Notify("DNS 设置已应用")
}

func (u *UI) setDNS(d settings.DNS) {
	u.A.Settings.DNS = d
	u.A.Settings.IPv6 = d.IPv6
	u.dnsNameservers = strings.Join(d.Nameservers, "\n")
	u.dnsFallback = strings.Join(d.Fallback, "\n")
	u.dnsDefault = strings.Join(d.DefaultNameservers, "\n")
	u.dnsHosts = hostsText(d.Hosts)
	u.A.Save()
	u.A.ApplyDNS()
	u.A.Notify("DNS 已切换")
}

func (u *UI) dns(c *ui.Context) {
	t := c.Theme()
	a := u.A
	if !u.dnsLoaded {
		u.loadDNS()
	}

	card(c, func() {
		cardHeader(c, groupSystem, iconGlobe, "IPv6 与解析", "优先拥抱 IPv6，减少 IPv4 连接数限制")
		ui.Divider(c)
		settingRow(c, "原生 IPv6", "出站与 DNS 都使用 IPv6/AAAA；关闭后只走 IPv4", func() {
			on := a.Settings.IPv6
			ui.Switch(c, &on).OnChange(func() {
				a.Settings.IPv6 = on
				a.Settings.DNS.IPv6 = on
				a.Save()
				a.ApplyDNS()
			})
		})
		ui.Divider(c)
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "DNS 模式").FontSize(15)
				ui.Text(c, "Fake-IP 响应更快；兼容模式适合排查个别域名解析问题").FontSize(13).TextColor(t.TextMuted)
			})
			mode := 0
			if a.Settings.DNS.Mode == "redir-host" {
				mode = 1
			}
			if segmented(c, groupSystem, &mode, "Fake-IP 加速", "兼容模式").Width(250).Changed() {
				if mode == 1 {
					a.Settings.DNS.Mode = "redir-host"
				} else {
					a.Settings.DNS.Mode = "fake-ip"
				}
				a.Save()
				a.ApplyDNS()
			}
		})
	})

	card(c, func() {
		cardHeader(c, groupSystem, iconServer, "DNS 服务器", "每行一个：IP、DoH https://、DoT tls://")
		ui.Divider(c)
		ui.TextArea(c, &u.dnsNameservers).Label("主 DNS").Placeholder("https://dns.alidns.com/dns-query\n223.5.5.5").FillWidth().Height(96)
		ui.TextArea(c, &u.dnsFallback).Label("备用 DNS").Placeholder("https://dns.google/dns-query\n1.1.1.1").FillWidth().Height(80)
		ui.TextArea(c, &u.dnsDefault).Label("默认 DNS（解析 DoH 域名用）").Placeholder("223.5.5.5\n119.29.29.29").FillWidth().Height(72)
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			if ui.PrimaryButton(c, "保存并应用").Clicked() {
				u.saveDNS()
			}
			if ui.Button(c, "恢复推荐").Clicked() {
				u.setDNS(settings.RecommendedDNS())
			}
			if ui.Button(c, "国内 DoH").Clicked() {
				d := settings.RecommendedDNS()
				d.Nameservers = []string{"https://dns.alidns.com/dns-query", "https://doh.pub/dns-query", "223.5.5.5", "119.29.29.29"}
				d.Fallback = []string{"https://dns.google/dns-query", "https://cloudflare-dns.com/dns-query", "1.1.1.1", "8.8.8.8"}
				u.setDNS(d)
			}
			if ui.Button(c, "全球 DoH").Clicked() {
				d := settings.RecommendedDNS()
				d.Nameservers = []string{"https://cloudflare-dns.com/dns-query", "https://dns.google/dns-query", "1.1.1.1", "8.8.8.8"}
				d.Fallback = []string{"https://dns.alidns.com/dns-query", "https://doh.pub/dns-query", "223.5.5.5", "119.29.29.29"}
				u.setDNS(d)
			}
		})
	})

	card(c, func() {
		cardHeader(c, groupSystem, iconPin, "自定义记录", "每行一条：域名 IP；会覆盖订阅里的同名解析")
		ui.Divider(c)
		ui.TextArea(c, &u.dnsHosts).Label("Hosts 覆盖").Placeholder("example.com 1.2.3.4\nrouter.lan 192.168.1.1").FillWidth().Height(110)
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, fmt.Sprintf("当前 %d 条记录", len(parseHosts(u.dnsHosts)))).FontSize(12).TextColor(t.TextMuted)
			ui.Spacer(c).Grow(1)
			if ui.PrimaryButton(c, "保存并应用").Clicked() {
				u.saveDNS()
			}
		})
	})
}
