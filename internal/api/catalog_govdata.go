package api

// Mandi prices and air quality from data.gov.in (govdata.go).

func withGovData(groups []apiGroup) []apiGroup {
	return append(groups,
		apiGroup{
			ID: "mandi", Category: "money", Title: "Mandi prices",
			Tagline:   "Today's wholesale prices of vegetables, fruit, grain and pulses in India's markets, from Agmarknet.",
			Intro:     "The prices that agricultural markets (mandis) report to Agmarknet each day: minimum, maximum and modal price in rupees a quintal, by market, commodity, variety and grade. Commodities are found by Agmarknet's names or by everyday words in English, Hindi and Tamil (bhindi, okra, pyaz, vengayam, தக்காளி). From data.gov.in, checked every three hours: every price for the last 30 days, a daily summary by state for three years, a whole day as CSV, and the markets nearest a pincode.",
			SourceKey: "mandi",
			Endpoints: []endpoint{
				{Path: "/v1/mandi", Summary: "Prices by commodity, state, district or market", Live: true, Example: "/v1/mandi?commodity=Tomato&state=Tamil%20Nadu",
					Doc: "The latest day's prices unless date is given, 100 rows unless limit says otherwise. meta.matched says which commodity each name was taken for, with close names for one that is not known. With format=csv the whole day comes as a file, without the limit of 1,000 rows (each thousand rows counts as one request).",
					Params: []param{{Name: "commodity", In: "query", Type: "string", Doc: "As Agmarknet names it (Tomato, Onion, Paddy(Common) ..., see /v1/mandi/commodities) or an everyday word: bhindi, pyaz, aloo, vengayam, टमाटर, தக்காளி. Up to 50, repeated or with commas between them."},
						{Name: "state", In: "query", Type: "string", Doc: "Such as Tamil Nadu, or its code, TN."}, {Name: "district", In: "query", Type: "string", Doc: "Such as Dharmapuri."},
						{Name: "market", In: "query", Type: "string", Doc: "Part of a market's name."}, {Name: "date", In: "query", Type: "string", Doc: "YYYY-MM-DD, within the last 30 days. Default the latest."},
						{Name: "limit", In: "query", Type: "integer", Doc: "1 to 1000. Default 100, 1000 for several commodities, every row for CSV."},
						{Name: "format", In: "query", Type: "string", Enum: []string{"json", "csv"}, Doc: "csv gives a file of the day, filtered or whole. Default json."}}},
				{Path: "/v1/mandi/history", Summary: "A commodity's prices day by day", Live: true, Example: "/v1/mandi/history?commodity=Tomato&state=Tamil%20Nadu&days=30",
					Doc: "One row a day, in a state or in all of India: how many markets reported the commodity, the lowest and highest price, and the average of the markets' modal prices. Kept for three years; the record starts in December 2026.",
					Params: []param{{Name: "commodity", In: "query", Type: "string", Required: true, Doc: "One commodity, by Agmarknet's name or an everyday word."},
						{Name: "state", In: "query", Type: "string", Doc: "Such as Tamil Nadu, or TN. Default all of India."},
						{Name: "days", In: "query", Type: "integer", Doc: "1 to 1095, back from the latest day. Default 30."}}},
				{Path: "/v1/mandi/near", Summary: "Markets near a pincode", Live: true, Example: "/v1/mandi/near?pincode=637001&commodity=Tomato",
					Doc: "The nearest markets that reported in the last seven days, each with its latest prices: of the commodities asked for, or of everything it sold. Agmarknet gives no positions, so place says how good the distance is: town (the post office of the market's town) or district (only the middle of the district).",
					Params: []param{{Name: "pincode", In: "query", Type: "string", Doc: "Six digits."}, {Name: "lat", In: "query", Type: "number", Doc: "Latitude, if no pincode."}, {Name: "lng", In: "query", Type: "number", Doc: "Longitude, if no pincode."},
						{Name: "commodity", In: "query", Type: "string", Doc: "Only markets that sold it. Names as above, one or several."},
						{Name: "limit", In: "query", Type: "integer", Doc: "1 to 50 markets. Default 10."}}},
				{Path: "/v1/mandi/commodities", Summary: "What was reported on the latest day", Live: true, Example: "/v1/mandi/commodities?state=Karnataka",
					Doc:    "Each commodity with how many markets reported it and the range of their modal prices.",
					Params: []param{{Name: "state", In: "query", Type: "string", Doc: "Only this state's markets."}}},
			},
		},
		apiGroup{
			ID: "air-quality", Category: "places", Title: "Air quality",
			Tagline:   "The air quality index at CPCB's monitoring stations across India, updated hourly.",
			Intro:     "The latest readings of the Central Pollution Control Board's continuous monitoring stations (PM2.5, PM10, NO2, SO2, CO, ozone, NH3), from data.gov.in, refreshed hourly, with the National Air Quality Index and its band (Good to Severe) worked out per CPCB's rule. Find stations by city, state, name, or nearest to a point.",
			SourceKey: "air-quality",
			Endpoints: []endpoint{
				{Path: "/v1/air-quality", Summary: "Stations with their AQI and pollutants", Live: true, Example: "/v1/air-quality?city=Chennai",
					Doc: "Every station that matches, each with its AQI, category, the pollutant that sets it, and each pollutant's sub-index. With near, the five nearest stations and their distance.",
					Params: []param{{Name: "city", In: "query", Type: "string", Doc: "As CPCB names it: Delhi, Mumbai, Bengaluru, Chennai ..."},
						{Name: "state", In: "query", Type: "string", Doc: "Such as Tamil Nadu."}, {Name: "station", In: "query", Type: "string", Doc: "Part of a station's name."},
						{Name: "near", In: "query", Type: "string", Doc: "latitude,longitude: the five nearest stations."}}},
			},
		},
	)
}
