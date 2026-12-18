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
		Description: "隐蔽狙击手：远距生存与高速风筝，主动躲弹与脱离集火，3D提前量精准狙击",
		Factory:     func(name string) ui.AI { return NewSniper(name) },
	},
	{
		Name:        "brawler",
		Description: "重装突击手：高速差速冲锋贴脸，低仰角平射压制，残血短暂拉扯修复",
		Factory:     func(name string) ui.AI { return NewBrawler(name) },
	},
	{
		Name:        "dodger",
		Description: "闪避游侠（生存向）：全速倒车/侧移躲弹、规避交叉火力与高频游走反击",
		Factory:     func(name string) ui.AI { return NewDodger(name) },
	},
	{
		Name:        "interceptor",
		Description: "防空堡垒（防御生存向）：石弹空中拦截结合高速闪避，保留能量优先自保",
		Factory:     func(name string) ui.AI { return NewInterceptor(name) },
	},
	{
		Name:        "scavenger",
		Description: "拾荒续航者（长期生存向）：远离混战区搜集能量包与弹药，靠修复与续航拖垮对手",
		Factory:     func(name string) ui.AI { return NewScavenger(name) },
	},
	{
		Name:        "survivor",
		Description: "终局生存者（极致生存向）：生存绝对优先，避开多敌集火与消耗战，伺机收割残血并在残局控场",
		Factory:     func(name string) ui.AI { return NewSurvivor(name) },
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
