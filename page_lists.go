package main

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// product is one row of the list and of the table. `ui` tags rename a column
// or leave a field out of the table; ID is the list's key.
type product struct {
	ID       string  `ui:"-"`
	Name     string  `ui:"商品名称"`
	Category string  `ui:"分类"`
	Price    float64 `ui:"价格 (¥)"`
	Stock    int     `ui:"库存"`
}

// catalog is the sample data the lists page starts with.
var catalog = []product{
	{ID: "p1", Name: "机械键盘", Category: "外设", Price: 499, Stock: 32},
	{ID: "p2", Name: "4K 显示器", Category: "显示", Price: 2199, Stock: 12},
	{ID: "p3", Name: "人体工学椅", Category: "家具", Price: 1299, Stock: 6},
	{ID: "p4", Name: "无线鼠标", Category: "外设", Price: 199, Stock: 58},
	{ID: "p5", Name: "USB-C 扩展坞", Category: "配件", Price: 329, Stock: 21},
	{ID: "p6", Name: "降噪耳机", Category: "音频", Price: 899, Stock: 15},
	{ID: "p7", Name: "笔记本支架", Category: "配件", Price: 129, Stock: 40},
	{ID: "p8", Name: "桌面音箱", Category: "音频", Price: 599, Stock: 9},
	{ID: "p9", Name: "固态硬盘 2TB", Category: "存储", Price: 799, Stock: 18},
	{ID: "p10", Name: "显示器支架臂", Category: "配件", Price: 269, Stock: 14},
	{ID: "p11", Name: "65W 氮化镓充电器", Category: "配件", Price: 149, Stock: 37},
	{ID: "p12", Name: "智能台灯", Category: "家居", Price: 259, Stock: 23},
}

func (d *demo) listsPage() fluidui.Element {
	products := fluidui.NewProperty(append([]product(nil), catalog...))
	query := fluidui.NewProperty("")
	selected := fluidui.NewProperty(product{})
	nextID := len(catalog) + 1

	filtered := fluidui.Computed2(products, query, func(all []product, q string) []product {
		q = strings.ToLower(strings.TrimSpace(q))
		if q == "" {
			return all
		}
		out := make([]product, 0, len(all))
		for _, p := range all {
			if strings.Contains(strings.ToLower(p.Name), q) || strings.Contains(strings.ToLower(p.Category), q) {
				out = append(out, p)
			}
		}
		return out
	})
	hasSelection := fluidui.Computed(selected, func(p product) bool { return p.ID != "" })

	add := func() {
		id := nextID
		nextID++
		item := product{
			ID:       fmt.Sprintf("p%d", id),
			Name:     fmt.Sprintf("新品 #%d", id),
			Category: "新品",
			Price:    float64(99 + (id%5)*50),
			Stock:    10 + id%20,
		}
		// Clear the search first so the new row is in the list the selection
		// points into; a key no shown row has would clear it again.
		query.Set("")
		products.Update(func(all []product) []product { return append(all, item) })
		selected.Set(item)
	}
	remove := func() {
		sel := selected.Get()
		if sel.ID == "" {
			return
		}
		products.Update(func(all []product) []product {
			out := make([]product, 0, len(all))
			for _, p := range all {
				if p.ID != sel.ID {
					out = append(out, p)
				}
			}
			return out
		})
	}
	restock := func() {
		sel := selected.Get()
		if sel.ID == "" {
			return
		}
		updated := sel
		updated.Stock += 10
		products.Update(func(all []product) []product {
			out := make([]product, len(all))
			copy(out, all)
			for i := range out {
				if out[i].ID == sel.ID {
					out[i] = updated
				}
			}
			return out
		})
		selected.Set(updated)
	}

	productList := fluidui.List(filtered, func(p product) fluidui.Element {
		return fluidui.FlexRow(
			fluidui.FlexColumn(
				fluidui.Text(p.Name).FontSize(14).Weight(600),
				fluidui.Text(fmt.Sprintf("%s · 库存 %d", p.Category, p.Stock)).FontSize(12).Muted(),
			).Gap(2).Grow(1).MinWidth(fluidui.Px(0)),
			fluidui.Text(fmt.Sprintf("¥%.0f", p.Price)).FontSize(14).Weight(600),
		).Gap(10).Align(fluidui.AlignCenter).Padding(4, 10).Fluid()
	}).Key(func(p product) string { return p.ID }).
		Select(selected).
		ID(listWidgetID).
		Grow(1).
		MinHeight(fluidui.Px(0))

	listCard := card("商品列表", "键控列表只渲染可见行，与右侧表格共享搜索与选中项。",
		fluidui.Input().ID(listSearchID).Placeholder("搜索名称或分类").BindValue(query).Fluid(),
		row(
			fluidui.NewButton("新增商品", fluidui.ButtonProps{
				Icons:   fluidui.IconSlots{Leading: lucide.Plus},
				OnClick: add,
			}).ID(listAddID),
			fluidui.NewButton("删除所选", fluidui.ButtonProps{
				Variant: fluidui.Destructive,
				Icons:   fluidui.IconSlots{Leading: lucide.Trash},
				OnClick: remove,
			}).ID(listRemoveID).BindEnabled(hasSelection),
		),
		productList,
	).ID(listCardID).Basis(fluidui.Px(360)).Height(fluidui.Px(500))

	// The table shows the same filtered rows as the list. Both Select the same
	// property, and a list clears a selection whose key none of its rows has,
	// so two different row sets could not share one selection.
	productTable := fluidui.TableOf(filtered).
		Key(func(p product) string { return p.ID }).
		Select(selected).
		ID(tableWidgetID).
		Grow(1).
		MinHeight(fluidui.Px(0))

	tableCard := card("商品表格", "TableOf 由结构体字段生成列，点击表头即可排序。", productTable).
		ID(tableCardID).Basis(fluidui.Px(380)).Height(fluidui.Px(316))

	detailName := fluidui.Computed(selected, func(p product) string {
		if p.ID == "" {
			return "尚未选择商品"
		}
		return p.Name
	})
	detailMeta := fluidui.Computed(selected, func(p product) string {
		if p.ID == "" {
			return "在上方列表或表格中点选一行，这里会显示它的详情。"
		}
		return fmt.Sprintf("%s · ¥%.0f · 编号 %s", p.Category, p.Price, p.ID)
	})
	detailStock := fluidui.Computed(selected, func(p product) string {
		if p.ID == "" {
			return ""
		}
		if p.Stock < 10 {
			return fmt.Sprintf("库存紧张：仅剩 %d 件", p.Stock)
		}
		return fmt.Sprintf("库存充足：%d 件", p.Stock)
	})

	detailCard := card("所选商品", "列表与表格共享同一个选中项。",
		fluidui.Text("").ID(detailNameID).BindText(detailName).FontSize(18).Weight(700),
		fluidui.Text("").ID(detailMetaID).BindText(detailMeta).FontSize(13).Muted(),
		row(
			fluidui.Text("").ID(detailStockID).BindText(detailStock).FontSize(13).Weight(600),
			fluidui.NewButton("补货 +10", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				OnClick: restock,
			}).ID(detailRestockID).BindEnabled(hasSelection),
		),
	).ID(detailCardID).Basis(fluidui.Px(380))

	right := fluidui.FlexColumn(tableCard, detailCard).Gap(16).
		Grow(1).Basis(fluidui.Px(400)).MinWidth(fluidui.Px(340))
	body := fluidui.FlexRow(listCard, right).Gap(16).Wrap().Align(fluidui.AlignStart)

	return page(pageLists, "列表与表格",
		"键控列表按需渲染、表格按结构体生成并支持点击排序，二者共享同一个选中项。",
		body,
	)
}
