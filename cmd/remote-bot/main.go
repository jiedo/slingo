package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"net/http"
	"strings"
	"time"
)

type httpBot struct {
	server string
	botID  string
	client *http.Client
}

type cmdReq struct {
	BotID     string      `json:"bot_id"`
	Name      string      `json:"name"`
	Parameter interface{} `json:"parameter,omitempty"`
}

type cmdResp struct {
	OK       bool            `json:"ok"`
	GameOver bool            `json:"game_over"`
	Result   json.RawMessage `json:"result"`
	Error    string          `json:"error"`
}

func (b *httpBot) join(name string) error {
	body, _ := json.Marshal(map[string]string{"name": name})
	resp, err := b.client.Post(b.server+"/api/ai/join", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var out struct {
		OK    bool   `json:"ok"`
		BotID string `json:"bot_id"`
		Name  string `json:"name"`
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return err
	}
	if !out.OK {
		return fmt.Errorf("join rejected: %s", out.Error)
	}
	b.botID = out.BotID
	log.Printf("Joined server as %s (bot_id=%s)", out.Name, out.BotID)
	return nil
}

func (b *httpBot) call(name string, param interface{}) (json.RawMessage, bool, error) {
	body, _ := json.Marshal(cmdReq{
		BotID:     b.botID,
		Name:      name,
		Parameter: param,
	})
	resp, err := b.client.Post(b.server+"/api/ai/command", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, false, err
	}
	defer resp.Body.Close()

	var out cmdResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, false, err
	}
	if out.GameOver {
		return nil, true, nil
	}
	if !out.OK {
		return nil, false, fmt.Errorf("command %s error: %s", name, out.Error)
	}
	return out.Result, false, nil
}

func main() {
	server := flag.String("server", "http://127.0.0.1:8080", "Slingo server URL")
	name := flag.String("name", "remote-sniper", "Bot display name")
	flag.Parse()

	bot := &httpBot{
		server: strings.TrimRight(*server, "/"),
		client: &http.Client{Timeout: 30 * time.Second},
	}

	if err := bot.join(*name); err != nil {
		log.Fatalf("failed to join: %v", err)
	}

	step := 0
	for {
		step++
		rawState, over, err := bot.call("get_state", nil)
		if over {
			log.Printf("Battle ended. Remote bot exiting.")
			return
		}
		if err != nil {
			log.Fatalf("get_state failed: %v", err)
		}
		var state [2]int
		_ = json.Unmarshal(rawState, &state)
		energy, life := state[0], state[1]
		if life <= 0 {
			return
		}

		if life < 60 && energy >= 55 {
			_, over, _ = bot.call("repair", map[string]int{"life_point": 10})
			if over {
				return
			}
		}

		rawLoaded, over, _ := bot.call("is_loaded", nil)
		if over {
			return
		}
		var loaded bool
		_ = json.Unmarshal(rawLoaded, &loaded)
		if !loaded {
			rawCart, over, _ := bot.call("get_cartridge", nil)
			if over {
				return
			}
			var cart [2]int
			_ = json.Unmarshal(rawCart, &cart)
			if cart[0] > 0 {
				_, over, _ = bot.call("reload", map[string]string{"material": "plumbum"})
			} else if cart[1] > 0 {
				_, over, _ = bot.call("reload", map[string]string{"material": "stone"})
			} else {
				_, over, _ = bot.call("pick_up", map[string]interface{}{"material": "plumbum", "number": 2})
			}
			if over {
				return
			}
		}

		rawPos, over, _ := bot.call("get_position", nil)
		if over {
			return
		}
		var pos struct {
			X float64
			Y float64
			Z float64
		}
		_ = json.Unmarshal(rawPos, &pos)

		rawScan, over, _ := bot.call("scan", map[string]float64{
			"direction": 0,
			"scope":     360,
			"distance":  160,
		})
		if over {
			return
		}
		var scanRes struct {
			Slings []struct {
				Pos struct {
					X float64
					Y float64
					Z float64
				}
			}
		}
		_ = json.Unmarshal(rawScan, &scanRes)

		if len(scanRes.Slings) > 0 {
			t := scanRes.Slings[0]
			dx := t.Pos.X - pos.X
			dy := t.Pos.Y - pos.Y
			dist := math.Hypot(dx, dy)
			bearing := math.Atan2(dy, dx) * 180.0 / math.Pi
			if bearing < 0 {
				bearing += 360.0
			}
			if bearing >= 360.0 {
				bearing = 0
			}

			elev := 45.0
			speed := math.Sqrt(dist * 9.8)
			if speed < 5.0 {
				speed = 5.0
			}
			_, over, _ = bot.call("aim", map[string]float64{"direction": bearing, "elevation": elev})
			if over {
				return
			}
			_, over, _ = bot.call("fire", map[string]float64{"speed": speed})
			if over {
				return
			}

			if step%2 == 0 {
				_, over, _ = bot.call("run", map[string]float64{"left_wheel_force": 18, "right_wheel_force": 24})
			} else {
				_, over, _ = bot.call("run", map[string]float64{"left_wheel_force": 24, "right_wheel_force": 18})
			}
			if over {
				return
			}
		} else {
			_, over, _ = bot.call("run", map[string]float64{"left_wheel_force": 15, "right_wheel_force": 10})
			if over {
				return
			}
		}
	}
}
