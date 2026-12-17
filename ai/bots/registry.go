package bots

import (
	"fmt"
	"strings"

	"slingo/ai/ibot"
	"slingo/ui"
)

type Spec struct {
	Name        string
	Description string
	Factory     func(displayName string) ui.AI
}

var registry = []Spec{
	{
		Name:        "sniper",
		Description: "精准狙击手：3D高差+运动提前量预判，优先铅弹，保持中远距离拉扯",
		Factory:     func(name string) ui.AI { return NewSniper(name) },
	},
	{
		Name:        "brawler",
		Description: "重装突击手：主动差速冲锋贴脸，低仰角高速平射压制",
		Factory:     func(name string) ui.AI { return NewBrawler(name) },
	},
	{
		Name:        "dodger",
		Description: "闪避游侠：预测来袭炮弹落点并垂直侧移闪避，高机动游击反击",
		Factory:     func(name string) ui.AI { return NewDodger(name) },
	},
	{
		Name:        "interceptor",
		Description: "防空拦截手：监测高威胁来弹并尝试用石弹空中拦截，间隙对敌反击",
		Factory:     func(name string) ui.AI { return NewInterceptor(name) },
	},
	{
		Name:        "scavenger",
		Description: "拾荒续航流：主动导航拾取场上完好弹药（含敌方落地铅弹），持久消耗",
		Factory:     func(name string) ui.AI { return NewScavenger(name) },
	},
	{
		Name:        "ibot",
		Description: "经典基准Bot：基础平地抛物线估算与简单机动（作为参照组）",
		Factory:     func(name string) ui.AI { return ibot.New(name) },
	},
}

func ListSpecs() []Spec {
	out := make([]Spec, len(registry))
	copy(out, registry)
	return out
}

func NewByKind(kind, displayName string) (ui.AI, error) {
	key := strings.ToLower(strings.TrimSpace(kind))
	for _, spec := range registry {
		if spec.Name == key {
			if displayName == "" {
				displayName = spec.Name
			}
			return spec.Factory(displayName), nil
		}
	}
	names := make([]string, 0, len(registry))
	for _, s := range registry {
		names = append(names, s.Name)
	}
	return nil, fmt.Errorf("unknown bot type %q (available: %s)", kind, strings.Join(names, ", "))
}
