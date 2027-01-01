package api

import "net/url"

// MCP tools for mandi prices and air quality.

func init() {
	changingTools["get_mandi_prices"] = true
	changingTools["get_air_quality"] = true
	mcpTools = append(mcpTools,
		mcpTool{
			Name:        "get_mandi_prices",
			Description: "Wholesale prices of farm commodities (Tomato, Onion, Potato, rice, pulses...) in India's markets, from Agmarknet: min, max and modal price in rupees a quintal, by market, on the latest day. Everyday names work (bhindi, pyaz, aloo, vengayam). Filter by state, district or market; with pincode, the nearest markets and their distance; with days, one commodity's daily average, low and high over time in a state or all of India.",
			InputSchema: schema(nil, map[string]any{
				"commodity": text("Agmarknet's name or an everyday one, such as Tomato, pyaz or okra. Several with commas between them, except with days."), "state": text("Such as Tamil Nadu."),
				"district": text("Such as Dharmapuri."), "market": text("Part of a market's name."),
				"date":    text("YYYY-MM-DD within the last 30 days. Default the latest."),
				"pincode": text("Six digits: the markets nearest to it."),
				"days":    map[string]any{"type": "integer", "description": "History of one commodity for this many days, 1 to 1095."},
			}),
			send: func(args map[string]any) (toolRequest, error) {
				path, keys := "/v1/mandi", []string{"commodity", "state", "district", "market", "date"}
				if arg(args, "pincode") != "" {
					path, keys = "/v1/mandi/near", []string{"pincode", "commodity"}
				} else if arg(args, "days") != "" {
					path, keys = "/v1/mandi/history", []string{"commodity", "state", "days"}
				}
				q := url.Values{}
				for _, k := range keys {
					if v := arg(args, k); v != "" {
						q.Set(k, v)
					}
				}
				return toolRequest{path: path + "?" + q.Encode()}, nil
			},
		},
		mcpTool{
			Name:        "get_air_quality",
			Description: "The air quality index (AQI) at CPCB's monitoring stations in an Indian city or state, or the five nearest a point, with each pollutant (PM2.5, PM10, NO2, ozone...). Updated hourly.",
			InputSchema: schema(nil, map[string]any{
				"city": text("Such as Delhi, Chennai, Bengaluru."), "state": text("Such as Tamil Nadu."),
				"near": text("latitude,longitude, such as 13.08,80.27: the five nearest stations."),
			}),
			send: func(args map[string]any) (toolRequest, error) {
				q := url.Values{}
				for _, k := range []string{"city", "state", "near"} {
					if v := arg(args, k); v != "" {
						q.Set(k, v)
					}
				}
				return toolRequest{path: "/v1/air-quality?" + q.Encode()}, nil
			},
		},
	)
}
