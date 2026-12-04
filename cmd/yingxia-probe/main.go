// yingxia-probe checks the CMS workflow of a user-supplied configuration.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/tangoui/yingxia-player/internal/site"
	"github.com/tangoui/yingxia-player/internal/tvbox"
)

func main() {
	n := flag.Int("n", 5, "number of sites to check in configuration order")
	timeout := flag.Duration("timeout", 8*time.Second, "timeout for each operation")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: yingxia-probe [-n 5] [-timeout 8s] CONFIG")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 || *n < 1 || *timeout <= 0 {
		flag.Usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Stdout, &http.Client{Timeout: *timeout}, flag.Arg(0), *n, *timeout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, out io.Writer, client *http.Client, address string, n int, timeout time.Duration) error {
	start := time.Now()
	cfg, err := tvbox.Load(ctx, client, address)
	if err != nil {
		return fmt.Errorf("读取配置: %w", err)
	}
	fmt.Fprintf(out, "配置 %d 个站点 · %s\n", len(cfg.Sites), time.Since(start).Round(time.Millisecond))
	for _, warning := range cfg.Warnings {
		fmt.Fprintf(out, "仓库提示 %s\n", warning)
	}
	success, failed, skipped := 0, 0, 0
	for _, spec := range cfg.Sites[:min(n, len(cfg.Sites))] {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		fmt.Fprintf(out, "\n%s (type %d)\n", spec.Name, spec.Type)
		if spec.Type != 0 && spec.Type != 1 {
			skipped++
			fmt.Fprintln(out, "  跳过脚本或其他站点类型")
			continue
		}
		provider, err := site.NewCMS(spec, client, "")
		if err == nil {
			err = probe(ctx, out, provider, timeout)
		}
		if err != nil {
			failed++
			fmt.Fprintln(out, "  失败", err)
		} else {
			success++
		}
	}
	fmt.Fprintf(out, "\n成功 %d · 失败 %d · 跳过 %d · 总耗时 %s\n", success, failed, skipped, time.Since(start).Round(time.Millisecond))
	if success == 0 || failed > 0 {
		return fmt.Errorf("CMS 流程未全部通过")
	}
	return nil
}

func measure[T any](ctx context.Context, out io.Writer, name string, timeout time.Duration, fn func(context.Context) (T, error)) (T, error) {
	child, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	start := time.Now()
	result, err := fn(child)
	fmt.Fprintf(out, "  %-4s %s\n", name, time.Since(start).Round(time.Millisecond))
	if err != nil {
		return result, fmt.Errorf("%s: %w", name, err)
	}
	return result, nil
}

func probe(ctx context.Context, out io.Writer, s site.Provider, timeout time.Duration) error {
	home, err := measure(ctx, out, "首页", timeout, s.Home)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "  %d 个分类 · %d 条推荐 · %d 条最近更新\n", len(home.Categories), len(home.Recommended), len(home.Latest))
	id := ""
	if len(home.Categories) > 0 {
		id = home.Categories[0].ID
	}
	page, err := measure(ctx, out, "分类", timeout, func(ctx context.Context) (site.Page, error) { return s.Category(ctx, id, 1) })
	if err != nil {
		return err
	}
	if len(page.Videos) == 0 {
		return fmt.Errorf("分类没有影片")
	}
	fmt.Fprintf(out, "  分类第 1 页 · %d 部影片\n", len(page.Videos))
	for _, category := range home.Categories {
		if dimensions := home.Filters[category.ID]; len(dimensions) > 0 {
			names := make([]string, 0, len(dimensions))
			for _, dimension := range dimensions {
				names = append(names, dimension.Name)
			}
			fmt.Fprintf(out, "  %s筛选 · %s\n", category.Name, strings.Join(names, "、"))
		}
	}
	if dimensions := home.Filters[id]; len(dimensions) > 0 {
		filter := dimensions[0]
		value := filter.Values[0]
		filtered, err := measure(ctx, out, "分类筛选", timeout, func(ctx context.Context) (site.Page, error) {
			return s.FilteredCategory(ctx, id, 1, map[string]string{filter.Key: value.Value})
		})
		if err != nil {
			return err
		}
		titles := make([]string, 0, len(filtered.Videos))
		for _, item := range filtered.Videos {
			titles = append(titles, item.Title)
		}
		fmt.Fprintf(out, "  %s = %s · %d 部影片 · %s\n", filter.Name, value.Name, len(filtered.Videos), strings.Join(titles, "、"))
	}
	video, err := measure(ctx, out, "详情", timeout, func(ctx context.Context) (site.Video, error) { return s.Detail(ctx, page.Videos[0].ID) })
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "  %s · %d 条线路\n", video.Title, len(video.Routes))
	for _, route := range video.Routes {
		if len(route.Episodes) == 0 {
			continue
		}
		play, err := measure(ctx, out, "播放", timeout, func(ctx context.Context) (site.Playback, error) { return s.Play(ctx, route, route.Episodes[0]) })
		if err != nil {
			return err
		}
		// Print workflow metadata without echoing signed playback URLs.
		fmt.Fprintf(out, "  %s · %s · %s · 已解析地址（%d 字节）\n", video.Title, route.Name, route.Episodes[0].Name, len(play.Address))
		return nil
	}
	return fmt.Errorf("详情没有可用线路")
}
